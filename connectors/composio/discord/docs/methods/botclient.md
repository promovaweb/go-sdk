# BotClient (Discord (Composio) SDK para Go)

Executa ações do Discord como bot pelo Composio em servidores, canais, threads, mensagens, cargos, webhooks, eventos e moderação.

### BotClient.AddGroupDMUser

Adiciona uma pessoa a um grupo privado de mensagens diretas usando a autorização dela. Recurso marcado como descontinuado na integração do Discord pelo Composio.

**Quando usar:** Apenas ao manter integrações antigas que ainda incluem participantes em conversas diretas em grupo com permissão prévia de entrada. Em projetos novos, prefira organizar o atendimento em canais ou tópicos privados do servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) AddGroupDMUser(ctx context.Context, in AddGroupDMUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Nick` | `string` | Não | Apelido atribuído ao usuário dentro desse grupo. |
| `in.UserID` | `string` | Sim | Identificador do usuário que entra no grupo. |
| `in.ChannelID` | `string` | Sim | Identificador do canal de grupo de mensagens diretas. |
| `in.AccessToken` | `string` | Não | Token OAuth2 do usuário adicionado, com o escopo gdm.join. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e os dados devolvidos pelo Discord sobre o grupo atualizado, junto dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.AddGroupDMUser(ctx, discord.AddGroupDMUserParams{
	ChannelID:   "123456789012345678",
	UserID:      "234567890123456789",
	AccessToken: "token-oauth-exemplo",
	Nick:        "Ana Silva",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.AddGuildMember

Insere um usuário diretamente no servidor do Discord usando o token de autorização dele, já podendo definir apelido, cargos iniciais e estado de voz.

**Quando usar:** Útil quando alguém conclui um cadastro ou compra no seu site com login pelo Discord e você quer colocá-lo automaticamente no servidor da comunidade, já com o cargo do plano contratado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) AddGuildMember(ctx context.Context, in AddGuildMemberParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Deaf` | `*bool` | Não | Define se o usuário entra ensurdecido nos canais de voz do servidor. |
| `in.Mute` | `*bool` | Não | Define se o usuário entra silenciado nos canais de voz do servidor. |
| `in.Nick` | `string` | Não | Apelido inicial do membro dentro do servidor. |
| `in.Roles` | `[]string` | Não | Lista de identificadores de cargos atribuídos logo na entrada. |
| `in.UserID` | `string` | Sim | Snowflake do usuário que será incluído no servidor. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor onde o usuário será adicionado. |
| `in.AccessToken` | `string` | Sim | Token OAuth2 do usuário com escopo guilds.join para autorizar a entrada no servidor. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução contendo o identificador de registro e os dados do novo membro no servidor (ou resposta vazia caso a pessoa já participe), além dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.AddGuildMember(ctx, discord.AddGuildMemberParams{
	GuildID:     "123456789012345678",
	UserID:      "234567890123456789",
	AccessToken: "token-oauth-exemplo",
	Nick:        "Carlos Mendes",
	Roles:       []string{"345678901234567890"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.AddGuildMemberRole

Atribui um cargo existente a um membro do servidor, liberando os canais e permissões ligados a esse cargo.

**Quando usar:** Ideal para liberar acesso a áreas exclusivas assim que um aluno ativa a assinatura, conclui uma trilha ou passa a fazer parte da equipe de moderação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) AddGuildMemberRole(ctx context.Context, in AddGuildMemberRoleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.RoleID` | `string` | Sim | Snowflake do cargo que será concedido ao membro. |
| `in.UserID` | `string` | Sim | Snowflake do membro que receberá o cargo. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor onde o membro e o cargo estão cadastrados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e o retorno da API do Discord confirmando a atribuição do cargo, acompanhado dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.AddGuildMemberRole(ctx, discord.AddGuildMemberRoleParams{
	GuildID: "123456789012345678",
	UserID:  "234567890123456789",
	RoleID:  "345678901234567890",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.AddMyMessageReaction

Adiciona uma reação com emoji do próprio bot em uma mensagem específica; qualquer pessoa com acesso ao canal vê a reação abaixo da mensagem.

**Quando usar:** Serve para sinalizar visualmente que o bot recebeu um pedido de suporte, validou uma tarefa enviada no canal ou preparou opções de votação com emojis para a comunidade clicar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) AddMyMessageReaction(ctx context.Context, in AddMyMessageReactionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Emoji` | `string` | Sim | Símbolo Unicode ou identificador de emoji personalizado usado na reação. |
| `in.ChannelID` | `string` | Sim | Identificador do canal onde a mensagem foi publicada. |
| `in.MessageID` | `string` | Sim | Identificador da mensagem que receberá a reação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e a confirmação devolvida pelo Discord, junto dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.AddMyMessageReaction(ctx, discord.AddMyMessageReactionParams{
	ChannelID: "123456789012345678",
	MessageID: "456789012345678901",
	Emoji:     "✅",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.AddThreadMember

Inclui um usuário em uma thread específica do servidor para que ele passe a acompanhar e participar daquela conversa.

**Quando usar:** Funciona bem ao abrir uma thread de atendimento, projeto ou dúvida técnica e puxar automaticamente o cliente e o responsável interno sem precisar mencioná-los no texto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) AddThreadMember(ctx context.Context, in AddThreadMemberParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserID` | `string` | Sim | Identificador do usuário adicionado à thread. |
| `in.ChannelID` | `string` | Sim | Identificador da thread onde o usuário será inserido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e a confirmação de inclusão devolvida pelo Discord, mais os metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.AddThreadMember(ctx, discord.AddThreadMemberParams{
	ChannelID: "567890123456789012",
	UserID:    "234567890123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.BanMember

Bane permanentemente um usuário do servidor, impedindo que ele volte a entrar e removendo opcionalmente suas mensagens dos últimos dias. Exige confirmação explícita antes de executar.

**Quando usar:** Use nos fluxos de moderação com trava de segurança quando um moderador aprova o banimento de uma conta por spam, golpe ou quebra grave das regras da comunidade.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) BanMember(ctx context.Context, req BanMemberRequest) (ActionResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.GuildID` | `string` | Sim | Snowflake do servidor alvo, campo obrigatório. |
| `req.UserID` | `string` | Sim | Snowflake do usuário a ser banido, campo obrigatório. |
| `req.DeleteMessageSeconds` | `*int64` | Não | Janela em segundos (de 0 a 604800) de mensagens recentes do usuário a apagar. |
| `req.Confirm` | `bool` | Não | Precisa ser verdadeiro para liberar o banimento irreversível. |

**Retorno:** `(ActionResult, error)`. Um resumo da ação executada contendo o identificador de registro no Composio e o conteúdo bruto devolvido pela API.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução gerado pelo Composio. |
| `Raw` | `json.RawMessage` | Corpo JSON original retornado pela chamada, sem alterações. |

**Erros para tratar:**

- `ErrConfirmationRequired`: A confirmação explícita de banimento não foi marcada na chamada. Só habilite a confirmação após validar que o usuário deve mesmo ser banido.
- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
apagarSegundos := int64(86400)
res, err := botClient.BanMember(ctx, discord.BanMemberRequest{
	GuildID:              "123456789012345678",
	UserID:               "234567890123456789",
	DeleteMessageSeconds: &apagarSegundos,
	Confirm:              true,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.BanUserFromGuild

Bane permanentemente um usuário do servidor sem trava adicional de confirmação, bloqueando seu retorno e podendo apagar mensagens recentes enviadas por ele em até sete dias.

**Quando usar:** Indicado quando você quer chamar diretamente a ação de banimento do bot após já ter feito suas próprias validações de segurança e auditoria antes da requisição.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) BanUserFromGuild(ctx context.Context, in BanUserFromGuildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserID` | `string` | Sim | Identificador do usuário banido. |
| `in.GuildID` | `string` | Sim | Identificador do servidor de onde o usuário será banido. |
| `in.DeleteMessageSeconds` | `*int64` | Não | Quantidade de segundos (0 a 604800) do histórico de mensagens do usuário que deve ser removido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e a resposta devolvida pelo Discord, junto dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
apagarSegundos := int64(3600)
res, _, err := botClient.BanUserFromGuild(ctx, discord.BanUserFromGuildParams{
	GuildID:              "123456789012345678",
	UserID:               "234567890123456789",
	DeleteMessageSeconds: &apagarSegundos,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.BulkBanMembers

Bane permanentemente até 200 usuários únicos de uma só vez no servidor, impedindo o retorno dessas contas e apagando opcionalmente suas mensagens recentes. Exige confirmação explícita e separa quem foi banido de quem falhou.

**Quando usar:** Essencial para conter ataques coordenados de contas falsas ou ondas de spam com segurança, recebendo de volta a relação exata de contas removidas e eventuais pendências.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) BulkBanMembers(ctx context.Context, req BulkBanMembersRequest) (BulkBanResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.GuildID` | `string` | Sim | Snowflake do servidor onde o banimento em lote acontece, obrigatório. |
| `req.UserIDs` | `[]string` | Não | Lista com 1 a 200 snowflakes de usuários para banir. |
| `req.DeleteMessageSeconds` | `*int64` | Não | Intervalo em segundos (0 a 604800) de mensagens recentes removidas dos usuários banidos. |
| `req.Confirm` | `bool` | Não | Deve estar marcado como verdadeiro para autorizar o banimento em lote. |

**Retorno:** `(BulkBanResult, error)`. O resultado consolidado do lote com a lista de usuários banidos, a lista de usuários que não puderam ser banidos, o identificador de registro e a resposta bruta da API.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BannedUsers` | `[]string` | Snowflakes dos usuários que o Discord conseguiu banir. |
| `FailedUsers` | `[]string` | Snowflakes dos usuários que não puderam ser banidos. |
| `LogID` | `string` | Identificador do log de execução no Composio. |
| `Raw` | `json.RawMessage` | Resposta JSON bruta enviada pelo servidor sem modificações. |

**Erros para tratar:**

- `ErrConfirmationRequired`: A confirmação explícita do banimento em lote não foi habilitada. Ative a confirmação somente depois de conferir a lista de contas.
- `ErrBulkBanPartial`: Parte das contas foi banida, mas o Discord recusou um ou mais usuários da lista. Consulte as listas devolvidas no resultado para tratar apenas as falhas.
- `ErrUnrecognizedResponse`: A resposta de sucesso chegou fora do formato esperado para listar banidos e falhas. Verifique o conteúdo bruto retornado antes de repetir a ação.
- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
apagarSegundos := int64(86400)
res, err := botClient.BulkBanMembers(ctx, discord.BulkBanMembersRequest{
	GuildID:              "123456789012345678",
	UserIDs:              []string{"234567890123456789", "234567890123456790"},
	DeleteMessageSeconds: &apagarSegundos,
	Confirm:              true,
})
if err != nil {
	return err
}
fmt.Println(len(res.BannedUsers), len(res.FailedUsers))
```

### BotClient.BulkBanUsersFromGuild

Envia um banimento permanente em lote para até 200 usuários no servidor, removendo o acesso de todos eles e podendo apagar mensagens recentes em até sete dias.

**Quando usar:** Apropriado para rotinas que já controlam confirmação, deduplicação e leitura da resposta bruta por conta própria e precisam acionar diretamente o banimento coletivo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) BulkBanUsersFromGuild(ctx context.Context, in BulkBanUsersFromGuildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador do servidor onde ocorre o banimento. |
| `in.UserIDs` | `[]string` | Sim | Relação de identificadores de usuários a banir, até o limite de 200. |
| `in.DeleteMessageSeconds` | `*int64` | Não | Tempo em segundos (0 a 604800) de mensagens anteriores a apagar para os banidos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e os dados JSON do Discord listando contas banidas e eventuais falhas, além dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
apagarSegundos := int64(86400)
res, _, err := botClient.BulkBanUsersFromGuild(ctx, discord.BulkBanUsersFromGuildParams{
	GuildID:              "123456789012345678",
	UserIDs:              []string{"234567890123456789", "234567890123456790"},
	DeleteMessageSeconds: &apagarSegundos,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.BulkDeleteMessages

Apaga permanentemente de 2 a 100 mensagens de um canal de uma só vez, removendo-as do histórico visível para todos os membros.

**Quando usar:** Útil para limpar rapidamente uma sequência de spam, mensagens duplicadas de teste ou conteúdo impróprio recente dentro do limite de 14 dias imposto pelo Discord.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) BulkDeleteMessages(ctx context.Context, in BulkDeleteMessagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Messages` | `[]string` | Sim | Lista de 2 a 100 identificadores de mensagens para exclusão. |
| `in.ChannelID` | `string` | Sim | Identificador do canal de onde as mensagens serão removidas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e a confirmação de exclusão devolvida pelo Discord, junto dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.BulkDeleteMessages(ctx, discord.BulkDeleteMessagesParams{
	ChannelID: "123456789012345678",
	Messages:  []string{"456789012345678901", "456789012345678902"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ConnectedGuild

Descobre qual servidor está vinculado à conexão atual do bot e pode completar o retorno com o total aproximado de membros e pessoas online.

**Quando usar:** Prático na inicialização de um painel administrativo ou automação quando você não quer fixar o identificador do servidor manualmente e precisa exibir nome e tamanho da comunidade.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ConnectedGuild(ctx context.Context, req ConnectedGuildRequest) (GuildResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.WithCounts` | `bool` | Não | Quando verdadeiro, faz uma busca adicional para trazer contagens aproximadas de membros e usuários online. |

**Retorno:** `(GuildResult, error)`. Os dados do servidor conectado (identificador, nome e contagens aproximadas quando pedidas), acompanhados dos identificadores de registro e das respostas brutas de cada etapa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Guild` | `Guild` | Metadados do servidor ao qual o bot está conectado. |
| `LogIDs` | `[]string` | Identificadores de log de execução do Composio na ordem das chamadas realizadas. |
| `Raws` | `[]json.RawMessage` | Respostas JSON brutas coletadas em cada etapa da consulta. |

**Erros para tratar:**

- `ErrUnrecognizedResponse`: O retorno veio sem os dados básicos esperados do servidor conectado. Inspecione as respostas brutas devolvidas para diagnosticar a conexão.
- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, err := botClient.ConnectedGuild(ctx, discord.ConnectedGuildRequest{
	WithCounts: true,
})
if err != nil {
	return err
}
fmt.Println(res.Guild.ID, res.Guild.Name)
```

### BotClient.CreateApplicationCommand

Registra um comando global da aplicação (como comando de barra ou menu de contexto) disponível em todos os servidores onde o bot estiver. Marcado como descontinuado na integração do Composio.

**Quando usar:** Somente ao sustentar bots legados que ainda criam comandos globais por esta rota. Para registrar comandos em um servidor específico com ativação imediata, prefira a criação de comando por servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateApplicationCommand(ctx context.Context, in CreateApplicationCommandParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome do comando, entre 1 e 32 caracteres. |
| `in.Type` | `*int64` | Não | Tipo do comando: 1 para barra (padrão), 2 para menu de usuário e 3 para menu de mensagem. |
| `in.Options` | `[]json.RawMessage` | Não | Lista de até 25 objetos JSON que definem os parâmetros do comando. |
| `in.Description` | `string` | Não | Texto descritivo de 1 a 100 caracteres para comandos de barra. |
| `in.DmPermission` | `*bool` | Não | Define se o comando global pode ser usado em mensagens diretas. |
| `in.ApplicationID` | `string` | Sim | Snowflake da aplicação do Discord dona do comando. |
| `in.NameLocalizations` | `json.RawMessage` | Não | Objeto JSON com traduções do nome por idioma (1 a 32 caracteres cada). |
| `in.DescriptionLocalizations` | `json.RawMessage` | Não | Objeto JSON que mapeia códigos de idioma para traduções da descrição (1 a 100 caracteres cada). |
| `in.DefaultMemberPermissions` | `string` | Não | Máscara de bits em texto com as permissões exigidas para usar o comando. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e os dados do comando registrado no Discord, acompanhados dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.CreateApplicationCommand(ctx, discord.CreateApplicationCommandParams{
	ApplicationID: "123456789012345678",
	Name:          "status",
	Description:   "Consulta o status atual dos serviços da comunidade",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateAutoModerationRule

Cria uma regra de moderação automática no servidor para bloquear mensagens, enviar alertas ou silenciar membros quando palavras proibidas, spam ou excesso de menções forem detectados.

**Quando usar:** Recomendado ao padronizar a proteção de uma comunidade contra links maliciosos, divulgação não autorizada ou excesso de menções sem depender de um moderador humano o tempo todo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateAutoModerationRule(ctx context.Context, in CreateAutoModerationRuleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome da regra, de 1 a 100 caracteres. |
| `in.Actions` | `[]json.RawMessage` | Sim | Lista com até 5 objetos JSON de ações executadas quando a regra dispara. |
| `in.Enabled` | `*bool` | Não | Indica se a regra já nasce ativa. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor onde a regra será criada. |
| `in.EventType` | `int64` | Sim | Evento monitorado: 1 para envio de mensagem e 2 para atualização de membro. |
| `in.ExemptRoles` | `[]string` | Não | Até 20 identificadores de cargos isentos da regra. |
| `in.TriggerType` | `int64` | Sim | Tipo do gatilho: 1 palavra-chave (até 6 por servidor), 3 spam (1), 4 lista pronta (1), 5 spam de menções (1), entre outros. |
| `in.ExemptChannels` | `[]string` | Não | Até 50 identificadores de canais isentos da regra. |
| `in.TriggerMetadata` | `json.RawMessage` | Não | Objeto JSON com detalhes específicos do gatilho escolhido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e a configuração completa da regra criada no Discord, além dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
ativo := true
res, _, err := botClient.CreateAutoModerationRule(ctx, discord.CreateAutoModerationRuleParams{
	GuildID:         "123456789012345678",
	Name:            "Bloquear links de golpe",
	EventType:       1,
	TriggerType:     1,
	TriggerMetadata: json.RawMessage(`{"keyword_filter":["*premio-gratis*"]}`),
	Actions:         []json.RawMessage{json.RawMessage(`{"type":1}`)},
	Enabled:         &ativo,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateChannelInvite

Gera um link de convite para um canal do servidor, com controle de validade, limite de usos e acesso temporário.

**Quando usar:** Útil para enviar convites individuais e com prazo curto a clientes recém-aprovados, convidados de eventos ou participantes de uma turma fechada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateChannelInvite(ctx context.Context, in CreateChannelInviteParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Unique` | `*bool` | Não | Quando verdadeiro, força a criação de um código novo em vez de reaproveitar um convite parecido. |
| `in.MaxAge` | `*int64` | Não | Validade do convite em segundos; zero cria um convite sem expiração. |
| `in.MaxUses` | `*int64` | Não | Número máximo de usos permitidos; zero libera usos ilimitados. |
| `in.Temporary` | `*bool` | Não | Quando verdadeiro, concede entrada temporária ao convidado. |
| `in.ChannelID` | `string` | Sim | Identificador do canal para o qual o convite será emitido. |
| `in.TargetType` | `*int64` | Não | Tipo de destino associado a convites de canal de voz. |
| `in.TargetUserID` | `string` | Não | Identificador do usuário cuja transmissão será exibida. |
| `in.TargetApplicationID` | `string` | Não | Identificador da aplicação embutida aberta pelo convite de voz. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e os dados do convite criado pelo Discord (incluindo o código para montar o link), mais os metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
validade := int64(86400)
usos := int64(1)
unico := true
res, _, err := botClient.CreateChannelInvite(ctx, discord.CreateChannelInviteParams{
	ChannelID: "123456789012345678",
	MaxAge:    &validade,
	MaxUses:   &usos,
	Unique:    &unico,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateDM

Abre ou recupera o canal de mensagem direta entre o bot e um usuário específico, onde apenas o bot e essa pessoa veem a conversa.

**Quando usar:** Necessário antes de enviar um aviso privado, link de onboarding ou confirmação individual para um membro sem expor a mensagem nos canais públicos do servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateDM(ctx context.Context, in CreateDMParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Nicks` | `json.RawMessage` | Não | Objeto JSON com apelidos personalizados para participantes do grupo. |
| `in.RecipientID` | `string` | Não | Snowflake do destinatário ao abrir uma conversa individual. |
| `in.AccessTokens` | `[]string` | Não | Tokens OAuth2 de 1 a 9 usuários para montar um grupo de mensagens diretas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e os dados do canal de mensagem direta (incluindo o identificador do canal para envio posterior), junto dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.CreateDM(ctx, discord.CreateDMParams{
	RecipientID: "234567890123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateGuild

Cria um novo servidor do Discord pertencente ao bot, podendo já definir nome, descrição, canais e cargos iniciais. Marcado como descontinuado na integração do Composio.

**Quando usar:** Apenas em fluxos antigos que ainda provisionam servidores do zero pela conta do bot. No uso atual, conecte o bot a um servidor já existente e consulte o servidor vinculado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateGuild(ctx context.Context, in CreateGuildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Icon` | `string` | Não | Imagem 128x128 em base64 (JPEG, PNG ou GIF) para o ícone do servidor. |
| `in.Name` | `string` | Sim | Nome do servidor, entre 2 e 100 caracteres. |
| `in.Roles` | `[]json.RawMessage` | Não | Lista de objetos JSON com os cargos iniciais do servidor. |
| `in.Region` | `string` | Não | Identificador de região de voz, campo legado gerenciado automaticamente pelo Discord. |
| `in.Channels` | `[]json.RawMessage` | Não | Lista de objetos JSON com os canais criados inicialmente no servidor. |
| `in.AfkTimeout` | `*int64` | Não | Tempo de inatividade em segundos antes de mover o membro (60, 300, 900, 1800 ou 3600). |
| `in.Description` | `string` | Não | Texto de apresentação do servidor. |
| `in.AfkChannelID` | `string` | Não | Identificador do canal de voz para onde membros inativos são movidos. |
| `in.PreferredLocale` | `string` | Não | Idioma principal configurado para servidores da comunidade. |
| `in.SystemChannelID` | `string` | Não | Identificador do canal destinado às mensagens do sistema. |
| `in.VerificationLevel` | `*int64` | Não | Nível de verificação para novos membros: 0 nenhum, 1 baixo, 2 médio, 3 alto e 4 máximo. |
| `in.SystemChannelFlags` | `*int64` | Não | Máscara de bits que controla quais avisos automáticos vão para o canal do sistema. |
| `in.ExplicitContentFilter` | `*int64` | Não | Filtro de mídia explícita: 0 desativado, 1 membros sem cargo e 2 todos os membros. |
| `in.DefaultMessageNotifications` | `*int64` | Não | Nível padrão de notificações: 0 todas as mensagens e 1 apenas menções. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e o objeto completo do servidor criado no Discord, acompanhado dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.CreateGuild(ctx, discord.CreateGuildParams{
	Name:        "Comunidade Exemplo",
	Description: "Espaço de acompanhamento de alunos e projetos",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateGuildApplicationCommand

Cria ou atualiza um comando da aplicação (como comando de barra) restrito a um único servidor, ficando disponível imediatamente para os membros dele.

**Quando usar:** Escolha certa para publicar atalhos internos da sua comunidade, como consultar regras, abrir chamado de suporte ou testar novos comandos antes de distribuí-los amplamente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateGuildApplicationCommand(ctx context.Context, in CreateGuildApplicationCommandParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome do comando, entre 1 e 32 caracteres. |
| `in.Type` | `*int64` | Não | Tipo do comando: 1 barra (padrão), 2 menu de usuário ou 3 menu de mensagem. |
| `in.Options` | `[]json.RawMessage` | Não | Até 25 objetos JSON descrevendo as opções aceitas pelo comando. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor onde o comando será registrado. |
| `in.Description` | `string` | Não | Descrição de 1 a 100 caracteres para comandos de barra. |
| `in.DmPermission` | `*bool` | Não | Indica se o comando fica disponível em mensagens diretas. |
| `in.ApplicationID` | `string` | Sim | Snowflake da aplicação no Discord. |
| `in.NameLocalizations` | `json.RawMessage` | Não | Objeto JSON com traduções do nome por código de idioma. |
| `in.DescriptionLocalizations` | `json.RawMessage` | Não | Objeto JSON com traduções da descrição por código de idioma. |
| `in.DefaultMemberPermissions` | `string` | Não | Máscara de bits em texto com as permissões padrão exigidas dos membros. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e os detalhes do comando salvo para o servidor no Discord, além dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.CreateGuildApplicationCommand(ctx, discord.CreateGuildApplicationCommandParams{
	ApplicationID: "123456789012345678",
	GuildID:       "234567890123456789",
	Name:          "regras",
	Description:   "Exibe as regras de convivência da comunidade",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateGuildChannel

Cria um novo canal no servidor (como texto, voz, categoria, anúncios, palco ou fórum), com opção de definir categoria pai, descrição, modo lento e permissões.

**Quando usar:** Ótimo para montar automaticamente a estrutura de uma nova turma, abrir uma sala dedicada para um cliente ou criar um canal de projeto sob demanda.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateGuildChannel(ctx context.Context, in CreateGuildChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome do canal, de 1 a 100 caracteres. |
| `in.Nsfw` | `*bool` | Não | Marca o canal como restrito para maiores de idade. |
| `in.Type` | `*int64` | Não | Tipo do canal: 0 texto, 2 voz, 4 categoria, 5 anúncios, 13 palco e 15 fórum. |
| `in.Topic` | `string` | Não | Assunto exibido no topo do canal (até 1024 caracteres em texto e 4096 em fórum ou mídia). |
| `in.Bitrate` | `*int64` | Não | Taxa de bits de áudio em canais de voz (8000 a 96000; até 128000 em servidores VIP). |
| `in.GuildID` | `string` | Sim | Identificador do servidor onde o canal será criado. |
| `in.Position` | `*int64` | Não | Posição inicial do canal na ordenação da barra lateral. |
| `in.ParentID` | `string` | Não | Identificador da categoria pai onde o canal ficará agrupado. |
| `in.RtcRegion` | `string` | Não | Região de voz escolhida manualmente; omitir deixa no modo automático. |
| `in.UserLimit` | `*int64` | Não | Lotação máxima em canais de voz (0 sem limite, ou de 1 a 99). |
| `in.AvailableTags` | `[]json.RawMessage` | Não | Até 20 objetos JSON com as etiquetas disponíveis em canais de fórum ou mídia. |
| `in.DefaultSortOrder` | `*int64` | Não | Ordenação padrão de postagens no fórum: 0 atividade recente e 1 data de criação. |
| `in.VideoQualityMode` | `*int64` | Não | Qualidade de câmera em voz: 1 automática e 2 resolução 720p. |
| `in.RateLimitPerUser` | `*int64` | Não | Modo lento em segundos entre mensagens do mesmo usuário (0 a 21600). |
| `in.DefaultForumLayout` | `*int64` | Não | Visualização padrão do fórum: 0 não definido, 1 lista e 2 galeria. |
| `in.PermissionOverwrites` | `[]json.RawMessage` | Não | Lista de objetos JSON com sobrescritas de permissão por usuário ou cargo. |
| `in.DefaultReactionEmoji` | `json.RawMessage` | Não | Objeto JSON do emoji padrão sugerido em postagens de fórum ou mídia. |
| `in.DefaultAutoArchiveDuration` | `*int64` | Não | Tempo padrão em minutos para arquivar novas threads inativas (60, 1440, 4320 ou 10080). |
| `in.DefaultThreadRateLimitPerUser` | `*int64` | Não | Modo lento inicial aplicado às novas threads criadas no canal. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e os dados do canal recém-criado no Discord, junto dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
tipoTexto := int64(0)
res, _, err := botClient.CreateGuildChannel(ctx, discord.CreateGuildChannelParams{
	GuildID: "123456789012345678",
	Name:    "boas-vindas",
	Topic:   "Canal para apresentações dos novos membros",
	Type:    &tipoTexto,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateGuildEmoji

Adiciona um emoji personalizado ao servidor a partir de uma imagem codificada, podendo limitar o uso a cargos específicos.

**Quando usar:** Ajuda a manter a identidade visual da marca ou da comunidade nas reações e mensagens, enviando selos, ícones ou reações exclusivas para assinantes.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateGuildEmoji(ctx context.Context, in CreateGuildEmojiParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome atribuído ao novo emoji. |
| `in.Image` | `string` | Sim | Imagem do emoji codificada em data URI base64. |
| `in.Roles` | `[]string` | Não | Identificadores dos cargos autorizados a usar o emoji. |
| `in.GuildID` | `string` | Sim | Identificador do servidor onde o emoji será criado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e os dados do emoji criado no servidor (incluindo nome e identificador), mais os metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.CreateGuildEmoji(ctx, discord.CreateGuildEmojiParams{
	GuildID: "123456789012345678",
	Name:    "selo_comunidade",
	Image:   "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateGuildFromTemplate

Cria um novo servidor copiando canais, cargos e configurações de um modelo existente pelo código dele. Marcado como descontinuado na integração do Composio.

**Quando usar:** Apenas para manter rotinas legadas que replicam servidores a partir de modelos prontos. Para integrações novas, prefira operar sobre o servidor já conectado ao bot.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateGuildFromTemplate(ctx context.Context, in CreateGuildFromTemplateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Icon` | `string` | Não | Ícone 128x128 do servidor em formato data URI base64. |
| `in.Name` | `string` | Sim | Nome do novo servidor, de 2 a 100 caracteres. |
| `in.TemplateCode` | `string` | Sim | Código único do modelo de servidor utilizado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e os dados do servidor gerado a partir do modelo no Discord, além dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.CreateGuildFromTemplate(ctx, discord.CreateGuildFromTemplateParams{
	TemplateCode: "hgM48Av5Q69A",
	Name:         "Turma Nova Exemplo",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateGuildRole

Cria um novo cargo no servidor, definindo nome, cor, destaque na lista de membros, permissão de menção e conjunto de permissões.

**Quando usar:** Útil ao lançar um novo plano de assinatura, criar um grupo temporário para um evento ou separar permissões de uma equipe recém-formada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateGuildRole(ctx context.Context, in CreateGuildRoleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Icon` | `string` | Não | Hash ou dado de imagem personalizada para o ícone do cargo. |
| `in.Name` | `string` | Não | Nome do cargo criado. |
| `in.Color` | `*int64` | Não | Cor RGB do cargo representada como inteiro, por exemplo 16711680 para vermelho. |
| `in.Hoist` | `*bool` | Não | Quando verdadeiro, destaca os membros desse cargo em um grupo separado na lista lateral. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor onde o cargo será adicionado. |
| `in.Mentionable` | `*bool` | Não | Quando verdadeiro, permite que qualquer membro mencione o cargo. |
| `in.Permissions` | `string` | Não | Inteiro de permissões em texto resultante da combinação de flags do Discord. |
| `in.UnicodeEmoji` | `string` | Não | Emoji Unicode padrão exibido como ícone do cargo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e o objeto do cargo criado no Discord (incluindo seu identificador para atribuir a membros), junto dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
cor := int64(3447003)
destacar := true
mencionavel := true
res, _, err := botClient.CreateGuildRole(ctx, discord.CreateGuildRoleParams{
	GuildID:     "123456789012345678",
	Name:        "Moderador",
	Color:       &cor,
	Hoist:       &destacar,
	Mentionable: &mencionavel,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateGuildScheduledEvent

Agenda um evento no servidor (em canal de voz, palco ou local externo) com horário, descrição e capa, ficando visível na agenda do servidor para os membros confirmarem presença.

**Quando usar:** Perfeito para divulgar aulas ao vivo, encontros mensais de coworking ou transmissões da equipe diretamente no calendário do Discord assim que o evento é marcado no seu sistema.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateGuildScheduledEvent(ctx context.Context, in CreateGuildScheduledEventParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Título do evento agendado, de 1 a 100 caracteres. |
| `in.Image` | `string` | Não | Imagem de capa em formato data URI base64. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor onde o evento será agendado. |
| `in.ChannelID` | `string` | Não | Identificador do canal onde o evento será realizado. |
| `in.Description` | `string` | Não | Descrição do evento, entre 1 e 1000 caracteres. |
| `in.EntityType` | `int64` | Sim | Tipo de espaço do evento: 1 palco, 2 canal de voz e 3 evento externo. |
| `in.PrivacyLevel` | `*int64` | Não | Nível de privacidade definido para o evento. |
| `in.EntityMetadata` | `json.RawMessage` | Não | Objeto JSON com informações extras do local ou formato do evento. |
| `in.ScheduledEndTime` | `string` | Não | Data e hora previstas de término em formato ISO8601. |
| `in.ScheduledStartTime` | `string` | Sim | Data e hora de início em formato ISO8601, obrigatório. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e os dados do evento agendado no Discord, acompanhados dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
privacidade := int64(2)
res, _, err := botClient.CreateGuildScheduledEvent(ctx, discord.CreateGuildScheduledEventParams{
	GuildID:            "123456789012345678",
	Name:               "Encontro mensal da comunidade",
	Description:        "Sessão aberta de perguntas e demonstrações práticas",
	EntityType:         3,
	PrivacyLevel:       &privacidade,
	ScheduledStartTime: "2027-02-15T20:00:00Z",
	ScheduledEndTime:   "2027-02-15T21:30:00Z",
	EntityMetadata:     json.RawMessage(`{"location":"https://example.com/encontro"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateGuildSticker

Publica uma figurinha personalizada no servidor com nome, tags de busca e descrição, liberando seu uso nas conversas pelos membros.

**Quando usar:** Boa opção para enriquecer a comunidade com figurinhas temáticas de campanhas, conquistas de alunos ou mascotes da marca.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateGuildSticker(ctx context.Context, in CreateGuildStickerParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.File` | `json.RawMessage` | Sim | Arquivo da figurinha em PNG, APNG, GIF ou JSON Lottie, com limite de 512 KB. |
| `in.Name` | `string` | Sim | Nome da figurinha, entre 2 e 30 caracteres. |
| `in.Tags` | `string` | Sim | Palavras-chave separadas por vírgula (até 200 caracteres) usadas no autocompletar, equivalentes ao emoji relacionado. |
| `in.GuildID` | `string` | Sim | Identificador do servidor onde a figurinha será salva. |
| `in.Description` | `string` | Não | Descrição opcional da figurinha, vazia ou de 2 a 100 caracteres. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e os detalhes da figurinha criada no Discord, junto dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.CreateGuildSticker(ctx, discord.CreateGuildStickerParams{
	GuildID:     "123456789012345678",
	Name:        "ola_equipe",
	Tags:        "wave",
	Description: "Saudação para receber novos membros",
	File:        json.RawMessage(`{"name":"ola.png","mimetype":"image/png","s3key":"stickers/ola.png"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateGuildTemplate

Salva a estrutura atual de canais, categorias e cargos do servidor como um modelo reutilizável com código próprio.

**Quando usar:** Conveniente quando você finaliza a organização de um servidor padrão e quer gerar um modelo oficial para replicar a mesma estrutura em futuras comunidades ou ambientes de teste.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateGuildTemplate(ctx context.Context, in CreateGuildTemplateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome do novo modelo, de 1 a 100 caracteres. |
| `in.GuildID` | `string` | Sim | Identificador do servidor usado como base para o modelo. |
| `in.Description` | `string` | Não | Descrição opcional do modelo, de 0 a 120 caracteres. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e os dados do modelo gerado pelo Discord (incluindo o código de compartilhamento), além dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.CreateGuildTemplate(ctx, discord.CreateGuildTemplateParams{
	GuildID:     "123456789012345678",
	Name:        "Modelo de comunidade",
	Description: "Estrutura padrão de canais, categorias e cargos",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateInteractionResponse

Envia a resposta imediata do bot para uma interação de usuário (como comando de barra ou clique em botão); a resposta aparece no canal para todos ou somente para quem acionou o comando, conforme as opções enviadas.

**Quando usar:** Use dentro da janela curta de resposta logo após receber uma interação do Discord, para devolver uma mensagem de confirmação, atualizar um botão ou sinalizar que o bot está processando o pedido.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateInteractionResponse(ctx context.Context, in CreateInteractionResponseParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Data` | `json.RawMessage` | Não | Objeto JSON com o conteúdo da resposta de retorno da interação. |
| `in.Type` | `int64` | Sim | Tipo de retorno da interação, como 1 Pong, 4 mensagem imediata, 5 resposta adiada e 6 atualização adiada. |
| `in.InteractionID` | `string` | Sim | Identificador da interação original enviada pelo usuário. |
| `in.InteractionToken` | `string` | Sim | Token temporário de resposta da interação, válido por 15 minutos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o identificador de registro e a confirmação devolvida pelo Discord, acompanhados dos metadados HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.CreateInteractionResponse(ctx, discord.CreateInteractionResponseParams{
	InteractionID:    "678901234567890123",
	InteractionToken: "token-exemplo-interacao",
	Type:             4,
	Data:             json.RawMessage(`{"content":"Solicitação registrada com sucesso."}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateMessage

Publica uma mensagem em um canal do Discord usando a conta do bot, com texto, cartões incorporados, botões, figurinhas ou resposta a outra mensagem. Todo membro com acesso de leitura ao canal vê o conteúdo assim que ele é enviado.

**Quando usar:** Para enviar comunicados automáticos, alertas operacionais ou respostas do bot diretamente em um canal de texto ou tópico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateMessage(ctx context.Context, in CreateMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Tts` | `*bool` | Não | Ativa a leitura da mensagem por síntese de voz. |
| `in.Flags` | `*int64` | Não | Máscara de bits de flags da mensagem, como 4 para ocultar embeds e 64 para mensagem efêmera. |
| `in.Embeds` | `[]json.RawMessage` | Não | Lista com até 10 objetos JSON de embeds ricos. |
| `in.Content` | `string` | Não | Texto da mensagem, até 2000 caracteres. |
| `in.ChannelID` | `string` | Sim | Identificador do canal que receberá a mensagem. |
| `in.Components` | `[]json.RawMessage` | Não | Até 5 linhas de ação em JSON contendo botões ou menus interativos. |
| `in.StickerIDs` | `[]string` | Não | Até 3 identificadores de figurinhas acessíveis ao bot. |
| `in.AllowedMentions` | `json.RawMessage` | Não | Objeto JSON que define quais menções presentes no texto disparam notificações. |
| `in.MessageReference` | `json.RawMessage` | Não | Objeto JSON que aponta para a mensagem original ao enviar uma resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de registro e os dados da mensagem publicada pelo Discord, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.CreateMessage(ctx, discord.CreateMessageParams{
	ChannelID: "110203040506070809",
	Content:   "Aviso de manutencao programada para as 22h.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateStageInstance

Abre uma sessão ao vivo em um canal de palco do servidor com um tema definido. Os membros do servidor com acesso ao canal veem o palco ativo na lista lateral e, se a notificação de início for marcada, todos recebem o aviso.

**Quando usar:** Ao iniciar apresentações, transmissões de áudio moderadas ou encontros da comunidade em um canal de palco existente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateStageInstance(ctx context.Context, in CreateStageInstanceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Topic` | `string` | Sim | Assunto exibido na abertura do palco, de 1 a 120 caracteres. |
| `in.ChannelID` | `string` | Sim | Identificador do canal de palco (tipo 13) onde a sessão será aberta. |
| `in.PrivacyLevel` | `*int64` | Não | Nível de visibilidade do palco; use 2 para restringir ao servidor. |
| `in.SendStartNotification` | `*bool` | Não | Define se o início da sessão notifica todos com @everyone. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de registro e os dados da sessão de palco criada, além da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
privacidade := int64(2)
res, _, err := botClient.CreateStageInstance(ctx, discord.CreateStageInstanceParams{
	ChannelID:    "110203040506070810",
	Topic:        "Bate-papo ao vivo sobre novidades da comunidade",
	PrivacyLevel: &privacidade,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateThread

Cria um tópico novo dentro de um canal do servidor, sem depender de uma mensagem anterior, com nome, tempo de arquivamento automático e opções de convite ou etiquetas. Quem tem acesso ao canal enxerga tópicos públicos imediatamente, enquanto tópicos privados ficam visíveis apenas para moderadores e participantes adicionados.

**Quando usar:** Para organizar discussões separadas por assunto, abrir atendimentos em fóruns ou iniciar conversas dedicadas sem poluir o canal principal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateThread(ctx context.Context, in CreateThreadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Título da thread, de 1 a 100 caracteres. |
| `in.Type` | `*int64` | Não | Código numérico do tipo de thread a ser criada. |
| `in.Message` | `json.RawMessage` | Não | Objeto JSON da mensagem inicial publicada junto com a thread. |
| `in.Invitable` | `*bool` | Não | Permite que membros sem permissão de moderação convidem outros usuários. |
| `in.ChannelID` | `string` | Sim | Identificador do canal onde a thread será aberta. |
| `in.AppliedTags` | `[]string` | Não | Identificadores das etiquetas aplicadas à thread em canais de fórum. |
| `in.RateLimitPerUser` | `*int64` | Não | Modo lento em segundos (0 a 21600) para cada participante. |
| `in.AutoArchiveDuration` | `*int64` | Não | Minutos sem atividade até arquivar a thread automaticamente. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução contendo o registro e os dados do tópico recém-criado, acompanhado da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
arquivoMin := int64(1440)
res, _, err := botClient.CreateThread(ctx, discord.CreateThreadParams{
	ChannelID:           "110203040506070811",
	Name:                "duvidas-integracao",
	AutoArchiveDuration: &arquivoMin,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateThreadFromMessage

Abre um tópico público vinculado a uma mensagem específica de um canal de texto ou de anúncios. Todos os membros que conseguem ler o canal passam a ver o tópico acoplado à mensagem original.

**Quando usar:** Ao transformar um comunicado, dúvida ou relatório já postado em um espaço dedicado para respostas sem misturar o assunto no fluxo principal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateThreadFromMessage(ctx context.Context, in CreateThreadFromMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome da nova thread, entre 1 e 100 caracteres. |
| `in.ChannelID` | `string` | Sim | Identificador do canal onde a mensagem original está. |
| `in.MessageID` | `string` | Sim | Identificador da mensagem que dará origem à thread. |
| `in.RateLimitPerUser` | `*int64` | Não | Intervalo mínimo em segundos (0 a 21600) entre mensagens do mesmo participante. |
| `in.AutoArchiveDuration` | `*int64` | Não | Minutos de inatividade até o arquivamento automático da thread. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o registro e os dados do tópico associado à mensagem, mais a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.CreateThreadFromMessage(ctx, discord.CreateThreadFromMessageParams{
	ChannelID: "110203040506070811",
	MessageID: "220304050607080910",
	Name:      "discussao-relatorio-mensal",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CreateWebhook

Cria um webhook vinculado a um canal do servidor, com nome próprio e avatar opcional em imagem codificada, permitindo que sistemas externos enviem mensagens para esse canal. Os dados retornados incluem credenciais sensíveis do webhook, portanto trate a saída com cuidado.

**Quando usar:** Na configuração de integrações externas, como notificações de deploy, formulários ou monitoramento que precisam publicar em um canal específico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CreateWebhook(ctx context.Context, in CreateWebhookParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Sim | Nome do webhook, de 1 a 80 caracteres. |
| `in.Avatar` | `string` | Não | Imagem do avatar do webhook em formato data URI base64. |
| `in.ChannelID` | `string` | Sim | Identificador do canal onde o webhook será vinculado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de registro e os dados do webhook criado (incluindo identificador e token de envio), além da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.CreateWebhook(ctx, discord.CreateWebhookParams{
	ChannelID: "110203040506070812",
	Name:      "Alertas de Implantacao",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.CrosspostMessage

Republica uma mensagem de um canal de anúncios para todos os canais de outros servidores que seguem esse canal. A ação não pode ser desfeita e todos os membros dos servidores seguidores passam a visualizar o comunicado.

**Quando usar:** Depois de postar uma nota oficial ou atualização importante em um canal de anúncios que precisa chegar automaticamente aos servidores parceiros.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) CrosspostMessage(ctx context.Context, in CrosspostMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador do canal de anúncios onde a mensagem original está. |
| `in.MessageID` | `string` | Sim | Identificador da mensagem que será distribuída aos seguidores. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado da execução com o registro e os dados atualizados da mensagem republicada, junto da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.CrosspostMessage(ctx, discord.CrosspostMessageParams{
	ChannelID: "110203040506070813",
	MessageID: "220304050607080911",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteAllMessageReactions

Apaga de uma só vez todas as reações de todos os usuários em uma mensagem. A limpeza é definitiva e zera todos os contadores de emoji naquela postagem.

**Quando usar:** Para encerrar votações feitas por reação ou limpar reações inadequadas acumuladas em um aviso do servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteAllMessageReactions(ctx context.Context, in DeleteAllMessageReactionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador do canal da mensagem. |
| `in.MessageID` | `string` | Sim | Identificador da mensagem que terá todas as reações apagadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o registro da chamada e o retorno do Discord, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteAllMessageReactions(ctx, discord.DeleteAllMessageReactionsParams{
	ChannelID: "110203040506070811",
	MessageID: "220304050607080912",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteAllMessageReactionsByEmoji

Remove permanentemente todas as reações de um emoji específico em uma mensagem, mantendo intactas as reações com outros emojis. Nenhum usuário recupera a marcação removida.

**Quando usar:** Para retirar uma opção encerrada de enquete ou conter o uso abusivo de um emoji isolado sem apagar as demais reações válidas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteAllMessageReactionsByEmoji(ctx context.Context, in DeleteAllMessageReactionsByEmojiParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Emoji` | `string` | Sim | Símbolo Unicode ou emoji personalizado cujas reações serão removidas por completo. |
| `in.ChannelID` | `string` | Sim | Identificador do canal onde a mensagem se encontra. |
| `in.MessageID` | `string` | Sim | Identificador da mensagem alvo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o registro da operação e os dados devolvidos pelo Discord, além da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteAllMessageReactionsByEmoji(ctx, discord.DeleteAllMessageReactionsByEmojiParams{
	ChannelID: "110203040506070811",
	MessageID: "220304050607080912",
	Emoji:     "✅",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteApplicationCommand

Remove de forma definitiva um comando global da aplicação no Discord, tirando-o de todos os servidores onde o bot está instalado. Esta ação está marcada como obsoleta na documentação do pacote do Composio; prefira a exclusão de comandos por servidor quando possível.

**Quando usar:** Somente ao manter rotinas antigas que ainda precisam desativar comandos globais registrados fora de um servidor específico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteApplicationCommand(ctx context.Context, in DeleteApplicationCommandParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.CommandID` | `string` | Sim | Snowflake do comando que será excluído. |
| `in.ApplicationID` | `string` | Sim | Snowflake da aplicação proprietária do comando. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de registro e a resposta do Discord, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteApplicationCommand(ctx, discord.DeleteApplicationCommandParams{
	ApplicationID: "330405060708091011",
	CommandID:     "440506070809101112",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteAutoModerationRule

Exclui permanentemente uma regra de moderação automática de um servidor. A partir desse momento, o Discord deixa de filtrar ou bloquear mensagens com base nessa regra.

**Quando usar:** Ao desativar filtros obsoletos de palavras, links ou menções que não fazem mais parte da política do servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteAutoModerationRule(ctx context.Context, in DeleteAutoModerationRuleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.RuleID` | `string` | Sim | Snowflake da regra de moderação automática a excluir. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor onde a regra está configurada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o registro e a confirmação devolvida pelo Discord, mais a resposta HTTP do Composio e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteAutoModerationRule(ctx, discord.DeleteAutoModerationRuleParams{
	GuildID: "12000000000111213",
	RuleID:  "660708091011121314",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteChannel

Apaga um canal ou tópico do servidor de maneira irreversível, removendo junto todo o histórico de mensagens, permissões próprias e webhooks ligados a ele.

**Quando usar:** Para encerrar canais temporários de eventos, projetos finalizados ou categorias que não serão mais usadas no servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteChannel(ctx context.Context, in DeleteChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador do canal que será removido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o registro e os dados finais do canal excluído, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteChannel(ctx, discord.DeleteChannelParams{
	ChannelID: "110203040506070814",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteChannelPermissionOverwrite

Remove a regra específica de permissão aplicada a um cargo ou usuário em um canal. O alvo deixa de seguir essa exceção e volta a herdar as permissões padrão do servidor e da categoria.

**Quando usar:** Ao revogar acesso especial concedido temporariamente a um membro ou restaurar um cargo para as permissões herdadas do canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteChannelPermissionOverwrite(ctx context.Context, in DeleteChannelPermissionOverwriteParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador do canal do qual a sobrescrita será apagada. |
| `in.OverwriteID` | `string` | Sim | Identificador do usuário ou cargo cuja permissão específica será removida. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado da execução com o identificador de registro e a confirmação do Discord, a resposta HTTP do Composio e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteChannelPermissionOverwrite(ctx, discord.DeleteChannelPermissionOverwriteParams{
	ChannelID:   "110203040506070814",
	OverwriteID: "770809101112131415",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteGroupDMUser

Retira um usuário de uma conversa privada em grupo no Discord, impedindo que ele continue lendo ou enviando novas mensagens ali. Esta operação consta como obsoleta na documentação do pacote do Composio e deve ser evitada em integrações novas.

**Quando usar:** Apenas em fluxos legados que ainda administram participantes de grupos de mensagens diretas criados via aplicação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteGroupDMUser(ctx context.Context, in DeleteGroupDMUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserID` | `string` | Sim | Identificador do usuário que será removido do grupo. |
| `in.ChannelID` | `string` | Sim | Identificador do grupo de mensagens diretas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o registro e o retorno do Discord, acompanhado da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteGroupDMUser(ctx, discord.DeleteGroupDMUserParams{
	ChannelID: "110203040506070815",
	UserID:    "880910111213141516",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteGuild

Exclui permanentemente um servidor inteiro do Discord, apagando todos os canais, mensagens, cargos, emojis e membros vinculados sem possibilidade de recuperação. Só funciona quando o próprio bot é o dono do servidor.

**Quando usar:** Na remoção de servidores temporários ou ambientes de teste criados automaticamente pelo próprio bot.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteGuild(ctx context.Context, in DeleteGuildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador do servidor a ser apagado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de registro e a confirmação do Discord, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteGuild(ctx, discord.DeleteGuildParams{
	GuildID: "12000000000111214",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteGuildApplicationCommand

Remove permanentemente um comando de aplicação restrito a um único servidor. O comando desaparece imediatamente da lista de comandos daquele servidor, sem afetar outros servidores.

**Quando usar:** Para limpar comandos de teste ou aposentar atalhos exclusivos de um servidor específico sem impactar o restante da base.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteGuildApplicationCommand(ctx context.Context, in DeleteGuildApplicationCommandParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor onde o comando estava cadastrado. |
| `in.CommandID` | `string` | Sim | Snowflake do comando a excluir. |
| `in.ApplicationID` | `string` | Sim | Snowflake da aplicação no Discord. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o registro e a resposta do Discord, além da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteGuildApplicationCommand(ctx, discord.DeleteGuildApplicationCommandParams{
	GuildID:       "12000000000111213",
	ApplicationID: "330405060708091011",
	CommandID:     "440506070809101113",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteGuildEmoji

Apaga definitivamente um emoji personalizado do servidor. O espaço ocupado por ele volta a ficar livre e o emoji deixa de aparecer no seletor para todos os membros.

**Quando usar:** Ao liberar vagas de emojis personalizados ou retirar artes antigas que não representam mais a identidade do servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteGuildEmoji(ctx context.Context, in DeleteGuildEmojiParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.EmojiID` | `string` | Sim | Identificador do emoji personalizado que será excluído. |
| `in.GuildID` | `string` | Sim | Identificador do servidor dono do emoji. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o registro e o retorno do Discord, junto da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteGuildEmoji(ctx, discord.DeleteGuildEmojiParams{
	GuildID: "12000000000111213",
	EmojiID: "991011121314151617",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteGuildIntegration

Desvincula e exclui uma integração conectada ao servidor, removendo também o bot ou os cargos gerenciados que dependiam dela. A remoção não pode ser revertida automaticamente.

**Quando usar:** Para desligar conexões externas desativadas ou retirar integrações de terceiros que não devem mais atuar no servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteGuildIntegration(ctx context.Context, in DeleteGuildIntegrationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador do servidor onde a integração está instalada. |
| `in.IntegrationID` | `string` | Sim | Identificador da integração a remover. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado da execução com o registro e a confirmação do Discord, a resposta HTTP do Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteGuildIntegration(ctx, discord.DeleteGuildIntegrationParams{
	GuildID:       "12000000000111213",
	IntegrationID: "101112131415161718",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteGuildMember

Expulsa um membro do servidor imediatamente, encerrando o acesso dele aos canais e removendo seus cargos. Diferente do banimento, a pessoa ainda pode retornar se receber um novo convite válido.

**Quando usar:** Em ações de moderação que exigem remover um participante sem bloqueá-lo permanentemente, ou no desligamento de alunos e colaboradores.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteGuildMember(ctx context.Context, in DeleteGuildMemberParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserID` | `string` | Sim | Snowflake do usuário removido do servidor. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor de onde o membro será expulso. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de registro e a resposta do Discord, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteGuildMember(ctx, discord.DeleteGuildMemberParams{
	GuildID: "12000000000111213",
	UserID:  "880910111213141517",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteGuildMemberRole

Retira um cargo específico de um membro do servidor, sem expulsar a pessoa nem alterar os outros cargos que ela possui. As permissões ligadas exclusivamente àquele cargo deixam de valer na hora.

**Quando usar:** Ao encerrar o acesso de um assinante a canais exclusivos, trocar um participante de turma ou revogar privilégios temporários.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteGuildMemberRole(ctx context.Context, in DeleteGuildMemberRoleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.RoleID` | `string` | Sim | Snowflake do cargo a remover do membro. |
| `in.UserID` | `string` | Sim | Snowflake do membro que perderá o cargo. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor onde o membro atua. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o registro e a confirmação do Discord, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteGuildMemberRole(ctx, discord.DeleteGuildMemberRoleParams{
	GuildID: "12000000000111213",
	UserID:  "880910111213141517",
	RoleID:  "770809101112131416",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteGuildRole

Exclui permanentemente um cargo do servidor, retirando-o automaticamente de todos os membros que o possuíam e apagando suas permissões associadas nos canais.

**Quando usar:** Na limpeza de cargos antigos de eventos encerrados, turmas concluídas ou estruturas de permissão que foram substituídas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteGuildRole(ctx context.Context, in DeleteGuildRoleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.RoleID` | `string` | Sim | Snowflake do cargo que será removido. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor onde o cargo existe. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o registro e o retorno do Discord, acompanhado da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteGuildRole(ctx, discord.DeleteGuildRoleParams{
	GuildID: "12000000000111213",
	RoleID:  "770809101112131416",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteGuildScheduledEvent

Cancela e remove definitivamente um evento agendado do servidor. O evento some da agenda pública da comunidade e deixa de notificar os membros interessados.

**Quando usar:** Quando uma aula ao vivo, transmissão ou encontro programado precisa ser cancelado ou recriado com outro formato.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteGuildScheduledEvent(ctx context.Context, in DeleteGuildScheduledEventParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.EventID` | `string` | Sim | Snowflake do evento agendado a remover. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor onde o evento foi criado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o registro e a confirmação devolvida pelo Discord, mais a resposta HTTP do Composio e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteGuildScheduledEvent(ctx, discord.DeleteGuildScheduledEventParams{
	GuildID: "12000000000111213",
	EventID: "121314151617181920",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteGuildSticker

Apaga de vez uma figurinha personalizada do servidor, liberando o espaço ocupado e impedindo que os membros continuem enviando essa figurinha.

**Quando usar:** Para remover figurinhas fora de uso, liberar espaço no limite do servidor ou substituir pacotes visuais antigos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteGuildSticker(ctx context.Context, in DeleteGuildStickerParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador do servidor onde a figurinha está cadastrada. |
| `in.StickerID` | `string` | Sim | Identificador da figurinha a excluir. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de registro e a confirmação do Discord, a resposta HTTP do Composio e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteGuildSticker(ctx, discord.DeleteGuildStickerParams{
	GuildID:   "12000000000111213",
	StickerID: "131415161718192021",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteGuildTemplate

Exclui permanentemente um modelo de servidor identificado pelo código, invalidando o link de clonagem. Servidores já criados anteriormente a partir desse modelo continuam funcionando normalmente.

**Quando usar:** Ao encerrar o compartilhamento de uma estrutura pronta de canais e cargos ou invalidar um link de modelo antigo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteGuildTemplate(ctx context.Context, in DeleteGuildTemplateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador do servidor dono do modelo. |
| `in.TemplateCode` | `string` | Sim | Código único do modelo que será apagado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado da execução com o registro e os dados finais do modelo removido, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteGuildTemplate(ctx, discord.DeleteGuildTemplateParams{
	GuildID:      "12000000000111213",
	TemplateCode: "abCD12ef34",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteMessage

Apaga definitivamente uma mensagem específica de um canal, removendo texto, anexos e cartões da visualização de todos os membros. Não é possível desfazer a exclusão.

**Quando usar:** Na moderação de conteúdo impróprio, remoção de duplicidades ou limpeza de avisos temporários já vencidos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteMessage(ctx context.Context, in DeleteMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador do canal onde a mensagem está publicada. |
| `in.MessageID` | `string` | Sim | Identificador da mensagem que será removida. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado da execução com o identificador de registro e a confirmação do Discord, a resposta HTTP do Composio e o erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteMessage(ctx, discord.DeleteMessageParams{
	ChannelID: "110203040506070811",
	MessageID: "220304050607080913",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteMyMessageReaction

Retira apenas a reação adicionada pelo próprio bot com um emoji específico em uma mensagem, preservando intactas as reações dos demais participantes.

**Quando usar:** Ao limpar um indicador de processamento colocado pelo bot na mensagem depois que a tarefa termina ou falha.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteMyMessageReaction(ctx context.Context, in DeleteMyMessageReactionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Emoji` | `string` | Sim | Símbolo da reação a retirar, enviado como caractere Unicode (como '👍') ou no formato 'nome:id' para figuras personalizadas. |
| `in.ChannelID` | `string` | Sim | Canal onde a mensagem foi publicada. |
| `in.MessageID` | `string` | Sim | Mensagem da qual a reação do bot será retirada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o registro e a confirmação do Discord, além da resposta HTTP do Composio e do erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteMyMessageReaction(ctx, discord.DeleteMyMessageReactionParams{
	ChannelID: "110203040506070811",
	MessageID: "220304050607080913",
	Emoji:     "👍",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteOriginalWebhookMessage

Apaga permanentemente a mensagem inicial enviada por um webhook ou por uma interação de aplicativo, removendo o conteúdo da visualização de todos os membros do canal ou do tópico.

**Quando usar:** Quando uma resposta inicial publicada por webhook precisa ser retirada do ar após correção, cancelamento ou encerramento de um fluxo interativo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteOriginalWebhookMessage(ctx context.Context, in DeleteOriginalWebhookMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ThreadID` | `string` | Não | Thread onde a mensagem original está localizada, quando aplicável. |
| `in.WebhookID` | `string` | Sim | Identificador do webhook ou da aplicação responsável pela mensagem. |
| `in.WebhookToken` | `string` | Sim | Token secreto do webhook ou da interação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador do registro de execução no Composio, o corpo bruto retornado pelo Discord e os metadados HTTP da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro local de validação quando o identificador do webhook ou o token secreto é enviado vazio.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteOriginalWebhookMessage(context.Background(), discord.DeleteOriginalWebhookMessageParams{
	WebhookID:    "1100000000000000001",
	WebhookToken: "exemplo-token-webhook-inicial",
	ThreadID:     "1100000000000000042",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteStageInstance

Encerra imediatamente uma transmissão ao vivo em um canal de palco, removendo o assunto ativo e fechando a sessão para todos os ouvintes e palestrantes conectados.

**Quando usar:** Ao finalizar um evento de áudio agendado ou interromper uma transmissão em andamento de forma automatizada pelo bot.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteStageInstance(ctx context.Context, in DeleteStageInstanceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Canal de palco cuja instância ativa será removida. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador de rastreio da execução no Composio, os dados brutos devolvidos pelo Discord e os metadados HTTP da resposta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro de validação antes da chamada quando o identificador do canal de palco não é informado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteStageInstance(context.Background(), discord.DeleteStageInstanceParams{
	ChannelID: "1100000000000000010",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteThreadMember

Retira um participante específico de um tópico, cortando o acompanhamento daquela conversa e, em tópicos privados, removendo o acesso de leitura da pessoa.

**Quando usar:** Para moderar discussões em tópicos, limpar participantes inativos ou revogar acesso a um tópico privado sem expulsar a pessoa do servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteThreadMember(ctx context.Context, in DeleteThreadMemberParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserID` | `string` | Sim | Usuário que deixará de fazer parte da thread. |
| `in.ChannelID` | `string` | Sim | Thread de onde o participante será retirado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador da execução no Composio, o conteúdo bruto da resposta e os metadados HTTP retornados pelo transporte.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Falha na validação local se o identificador do tópico ou o identificador do usuário estiver em branco.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteThreadMember(context.Background(), discord.DeleteThreadMemberParams{
	ChannelID: "1100000000000000020",
	UserID:    "1100000000000000901",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteUserMessageReaction

Remove definitivamente a reação de um emoji específico deixada por um usuário em uma mensagem, atualizando a contagem visível para todos que leem o canal.

**Quando usar:** Em fluxos de votação, moderação de emojis inadequados ou limpeza de comandos acionados por reação em mensagens do servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteUserMessageReaction(ctx context.Context, in DeleteUserMessageReactionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Emoji` | `string` | Sim | Símbolo a remover, usando o caractere Unicode diretamente (como '👍') ou 'nome:id' para figuras personalizadas. |
| `in.UserID` | `string` | Sim | Autor da reação que será removida. |
| `in.ChannelID` | `string` | Sim | Canal que contém a mensagem. |
| `in.MessageID` | `string` | Sim | Mensagem que receberá a remoção da reação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o registro da execução no Composio, o retorno bruto da ferramenta e os metadados HTTP da requisição.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro antes do envio se faltarem o canal, a mensagem, o usuário ou o emoji.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteUserMessageReaction(context.Background(), discord.DeleteUserMessageReactionParams{
	ChannelID: "1100000000000000030",
	MessageID: "1100000000000000301",
	UserID:    "1100000000000000902",
	Emoji:     "👍",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteWebhook

Exclui permanentemente um webhook usando a autenticação do bot, invalidando na hora o endereço de envio e interrompendo integrações que publicavam no canal por meio dele.

**Quando usar:** Ao desativar uma integração antiga do servidor ou revogar um webhook comprometido usando as permissões administrativas do bot.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteWebhook(ctx context.Context, in DeleteWebhookParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.WebhookID` | `string` | Sim | Webhook que será excluído. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador do log no Composio, o payload bruto devolvido e os metadados HTTP da operação.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro local quando o identificador do webhook é omitido ou contém apenas espaços.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteWebhook(context.Background(), discord.DeleteWebhookParams{
	WebhookID: "1100000000000000040",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteWebhookByToken

Apaga permanentemente um webhook apresentando o próprio token secreto dele, desativando de vez o ponto de publicação sem depender de permissão administrativa extra do bot no canal.

**Quando usar:** Quando um serviço externo precisa desprovisionar o webhook que criou usando apenas o par identificador e token guardado localmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteWebhookByToken(ctx context.Context, in DeleteWebhookByTokenParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.WebhookID` | `string` | Sim | Identificador do webhook a ser excluído. |
| `in.WebhookToken` | `string` | Sim | Chave secreta que autoriza a exclusão do webhook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador de execução no Composio, os dados brutos da resposta e os metadados HTTP correspondentes.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro de validação se o identificador do webhook ou o token secreto estiver vazio.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteWebhookByToken(context.Background(), discord.DeleteWebhookByTokenParams{
	WebhookID:    "1100000000000000041",
	WebhookToken: "exemplo-token-exclusao-webhook",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.DeleteWebhookMessage

Apaga permanentemente uma mensagem específica publicada antes por um webhook, removendo-a do histórico visível para todos os leitores do canal ou do tópico.

**Quando usar:** Para retirar alertas obsoletos, avisos duplicados ou notificações temporárias postadas por um webhook no canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) DeleteWebhookMessage(ctx context.Context, in DeleteWebhookMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ThreadID` | `string` | Não | Thread onde a mensagem foi postada, caso esteja dentro de uma. |
| `in.MessageID` | `string` | Sim | Mensagem enviada pelo webhook que deve ser apagada. |
| `in.WebhookID` | `string` | Sim | Identificador do webhook autor da mensagem. |
| `in.WebhookToken` | `string` | Sim | Token secreto do webhook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador de execução no Composio, o corpo bruto retornado e os metadados HTTP da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Falha antes da requisição quando faltam o identificador da mensagem, o identificador do webhook ou o token secreto.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.DeleteWebhookMessage(context.Background(), discord.DeleteWebhookMessageParams{
	WebhookID:    "1100000000000000042",
	WebhookToken: "exemplo-token-webhook-mensagem",
	MessageID:    "1100000000000000420",
	ThreadID:     "1100000000000000421",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ExecuteGitHubCompatibleWebhook

Publica um evento no formato do GitHub por meio de um webhook do Discord, exibindo o cartão formatado para todos os membros com acesso de leitura ao canal ou tópico de destino.

**Quando usar:** Ao encaminhar notificações de push, pull requests, issues ou releases no formato nativo do GitHub para um canal de engenharia do servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ExecuteGitHubCompatibleWebhook(ctx context.Context, in ExecuteGitHubCompatibleWebhookParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Ref` | `string` | Não | Referência Git envolvida no evento, como o nome da branch ou tag. |
| `in.Wait` | `*bool` | Não | Quando verdadeiro, aguarda a confirmação do envio da mensagem antes de responder. |
| `in.Issue` | `json.RawMessage` | Não | Objeto da issue nos eventos relacionados a issues do GitHub. |
| `in.Action` | `string` | Não | Ação que disparou o evento do GitHub, como abertura ou fechamento. |
| `in.Answer` | `json.RawMessage` | Não | Objeto da resposta marcada em eventos de respostas do GitHub Discussions. |
| `in.Forced` | `*bool` | Não | Indica se o push enviado foi forçado. |
| `in.Forkee` | `json.RawMessage` | Não | Objeto do novo repositório criado em eventos de fork. |
| `in.Member` | `json.RawMessage` | Não | Objeto do usuário ou colaborador em eventos de membros. |
| `in.Review` | `json.RawMessage` | Não | Objeto da revisão em eventos de review de pull request. |
| `in.Sender` | `json.RawMessage` | Não | Usuário ou aplicação do GitHub que disparou o evento. |
| `in.Comment` | `json.RawMessage` | Não | Dados do comentário associado a eventos de comentário no GitHub. |
| `in.Commits` | `[]json.RawMessage` | Não | Lista com os detalhes dos commits incluídos em eventos de push. |
| `in.Compare` | `string` | Não | Endereço para visualizar a comparação de alterações do push. |
| `in.Release` | `json.RawMessage` | Não | Objeto da release em eventos de publicação de versão. |
| `in.RefType` | `string` | Não | Tipo da referência Git afetada, como branch ou tag. |
| `in.CheckRun` | `json.RawMessage` | Não | Objeto de verificação individual (Check Run) enviado por eventos de CI/CD. |
| `in.ThreadID` | `string` | Não | Thread de destino no canal do Discord para publicar a notificação. |
| `in.Discussion` | `json.RawMessage` | Não | Objeto da discussão em eventos do GitHub Discussions. |
| `in.Repository` | `json.RawMessage` | Não | Objeto com os metadados do repositório de origem no GitHub. |
| `in.WebhookID` | `string` | Sim | Identificador do webhook do Discord. |
| `in.CheckSuite` | `json.RawMessage` | Não | Objeto de conjunto de verificações (Check Suite) que agrupa execuções de CI/CD. |
| `in.HeadCommit` | `json.RawMessage` | Não | Objeto do commit mais recente em um evento de push. |
| `in.PullRequest` | `json.RawMessage` | Não | Objeto do pull request em eventos ligados a PRs. |
| `in.WebhookToken` | `string` | Sim | Token secreto do webhook do Discord. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador da execução no Composio, os dados brutos da resposta (incluindo a mensagem criada quando a espera de confirmação está ligada) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro local de validação quando o identificador do webhook ou o token secreto não é fornecido.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
wait := true
res, _, err := botClient.ExecuteGitHubCompatibleWebhook(context.Background(), discord.ExecuteGitHubCompatibleWebhookParams{
	WebhookID:    "1100000000000000050",
	WebhookToken: "exemplo-token-webhook-github",
	Action:       "published",
	Ref:          "refs/tags/v1.0.0",
	Compare:      "https://github.com/exemplo/projeto/compare/v0.9.0...v1.0.0",
	Wait:         &wait,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ExecuteSlackCompatibleWebhook

Publica uma mensagem no formato do Slack através de um webhook do Discord, tornando o texto e os anexos visíveis para todos que acompanham o canal ou o tópico escolhido.

**Quando usar:** Para reaproveitar integrações e alertas já montados no padrão do Slack e entregá-los em canais do Discord sem reescrever o payload.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ExecuteSlackCompatibleWebhook(ctx context.Context, in ExecuteSlackCompatibleWebhookParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Text` | `string` | Não | Conteúdo principal da mensagem, limitado a 2000 caracteres. |
| `in.Wait` | `*bool` | Não | Quando verdadeiro, espera a confirmação do servidor antes de concluir a resposta. |
| `in.IconURL` | `string` | Não | URL de imagem usada como avatar no lugar do ícone padrão do webhook. |
| `in.Username` | `string` | Não | Nome temporário que substitui o nome padrão do webhook (até 80 caracteres). |
| `in.ThreadID` | `string` | Não | Thread dentro do canal onde a mensagem será entregue. |
| `in.WebhookID` | `string` | Sim | Identificador do webhook do Discord. |
| `in.Attachments` | `[]json.RawMessage` | Não | Até 10 anexos no formato do Slack para formatação rica. |
| `in.WebhookToken` | `string` | Sim | Token secreto que autoriza o uso do webhook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador de rastreio no Composio, a resposta bruta do Discord e os metadados HTTP da execução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro local se o identificador do webhook ou o token secreto estiver vazio.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
wait := true
res, _, err := botClient.ExecuteSlackCompatibleWebhook(context.Background(), discord.ExecuteSlackCompatibleWebhookParams{
	WebhookID:    "1100000000000000051",
	WebhookToken: "exemplo-token-webhook-slack",
	Username:     "Alertas de Monitoramento",
	Text:         "Deploy concluido no ambiente de homologacao.",
	Wait:         &wait,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ExecuteWebhook

Publica uma mensagem completa via webhook do Discord com texto, cartões, enquete ou componentes interativos, visível imediatamente para todos os membros com leitura no canal ou tópico.

**Quando usar:** Para enviar comunicados automáticos, relatórios formatados ou abrir tópicos em canais de fórum com nome e avatar personalizados pelo webhook.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ExecuteWebhook(ctx context.Context, in ExecuteWebhookParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Tts` | `*bool` | Não | Ativa a leitura em voz alta (text-to-speech) para a mensagem. |
| `in.Poll` | `json.RawMessage` | Não | Objeto de enquete anexado à mensagem. |
| `in.Wait` | `*bool` | Não | Quando verdadeiro, aguarda a confirmação do Discord e retorna o objeto da mensagem criada. |
| `in.Flags` | `*int64` | Não | Máscara de bits com sinalizadores extras da mensagem. |
| `in.Embeds` | `[]json.RawMessage` | Não | Lista com até 10 embeds para conteúdo rico. |
| `in.Content` | `string` | Não | Texto da mensagem enviada pelo webhook, com até 2000 caracteres. |
| `in.Username` | `string` | Não | Nome temporário exibido no lugar do nome padrão do webhook (até 80 caracteres). |
| `in.ThreadID` | `string` | Não | Thread existente no canal do webhook que receberá a mensagem. |
| `in.AvatarURL` | `string` | Não | Endereço de imagem para substituir temporariamente o avatar do webhook. |
| `in.Components` | `[]json.RawMessage` | Não | Componentes interativos, como botões e menus, distribuídos em até 5 linhas de ação. |
| `in.WebhookID` | `string` | Sim | Identificador do webhook do Discord. |
| `in.ThreadName` | `string` | Não | Nome da nova thread criada ao disparar o webhook em um canal de fórum (até 100 caracteres). |
| `in.AppliedTags` | `[]string` | Não | Lista de identificadores de tags aplicadas ao criar uma thread em canal de fórum (usado com o nome da thread). |
| `in.WebhookToken` | `string` | Sim | Token secreto do webhook. |
| `in.AllowedMentions` | `json.RawMessage` | Não | Objeto que define quais menções no texto realmente geram notificação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador do log no Composio, os dados brutos da resposta (com o objeto da mensagem criada se a confirmação tiver sido solicitada) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro de validação local se o identificador do webhook ou o token secreto não forem preenchidos.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
wait := true
res, _, err := botClient.ExecuteWebhook(context.Background(), discord.ExecuteWebhookParams{
	WebhookID:    "1100000000000000052",
	WebhookToken: "exemplo-token-webhook-geral",
	Username:     "Boletim Diario",
	Content:      "Resumo operacional publicado para a equipe.",
	Wait:         &wait,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.FollowChannel

Inscreve um canal de destino para receber automaticamente as publicações de um canal de anúncios, replicando os avisos futuros para todos os membros que leem o canal receptor.

**Quando usar:** Quando você deseja espelhar comunicados oficiais de um canal de anúncios em outro canal do mesmo servidor ou de um servidor parceiro.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) FollowChannel(ctx context.Context, in FollowChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Canal de anúncios (tipo 5) que será seguido. |
| `in.WebhookChannelID` | `string` | Sim | Canal de destino que receberá as publicações encaminhadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador da execução no Composio, o objeto bruto da inscrição criada com o webhook de destino e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Falha na validação local se o canal de anúncios de origem ou o canal receptor de destino estiver vazio.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.FollowChannel(context.Background(), discord.FollowChannelParams{
	ChannelID:        "1100000000000000060",
	WebhookChannelID: "1100000000000000061",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.GetActiveGuildThreads

Lista todos os tópicos ativos de um servidor, incluindo tópicos públicos e privados acessíveis ao bot, sem modificar nada no servidor.

**Quando usar:** Para auditar conversas abertas no servidor, localizar tópicos ainda em andamento ou sincronizar um painel interno de discussões.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetActiveGuildThreads(ctx context.Context, in GetActiveGuildThreadsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Servidor do qual serão buscadas as threads ativas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador do registro no Composio, os dados brutos contendo a lista de tópicos ativos e seus membros, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro de validação local quando o identificador do servidor não é informado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetActiveGuildThreads(context.Background(), discord.GetActiveGuildThreadsParams{
	GuildID: "1100000000000000070",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetApplication

Consulta os dados cadastrais de um aplicativo do Discord, como nome, descrição, configurações públicas e bandeiras associadas.

**Quando usar:** Para conferir metadados do próprio aplicativo do bot ou validar a configuração de uma integração antes de registrar comandos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetApplication(ctx context.Context, in GetApplicationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ApplicationID` | `string` | Sim | Snowflake da aplicação que será consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador de execução no Composio, o JSON bruto com os detalhes do aplicativo e os metadados HTTP da consulta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro local se o identificador do aplicativo estiver vazio.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetApplication(context.Background(), discord.GetApplicationParams{
	ApplicationID: "1100000000000000080",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetApplicationCommand

Busca a definição completa de um comando global de aplicativo, incluindo nome, descrição, opções e permissões padrão.

**Quando usar:** Ao inspecionar um comando de barra já registrado globalmente para comparar com o esquema esperado antes de atualizá-lo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetApplicationCommand(ctx context.Context, in GetApplicationCommandParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.CommandID` | `string` | Sim | Snowflake do comando global a consultar. |
| `in.ApplicationID` | `string` | Sim | Snowflake da aplicação dona do comando. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador da execução no Composio, o payload bruto com o objeto do comando global e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro de validação local se o identificador do aplicativo ou o identificador do comando estiver em branco.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetApplicationCommand(context.Background(), discord.GetApplicationCommandParams{
	ApplicationID: "1100000000000000080",
	CommandID:     "1100000000000000081",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetApplicationRoleConnectionsMetadata

Recupera os registros de metadados usados pelo aplicativo para conceder cargos vinculados a contas externas no Discord.

**Quando usar:** Para conferir quais campos e regras de vínculo de cargo já estão publicados no aplicativo antes de atualizar a lista.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetApplicationRoleConnectionsMetadata(ctx context.Context, in GetApplicationRoleConnectionsMetadataParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ApplicationID` | `string` | Sim | Snowflake da aplicação cujos metadados de conexão de cargo serão lidos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador do log no Composio, a lista bruta de registros de metadados de vínculo de cargo e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro local quando o identificador do aplicativo não é fornecido.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetApplicationRoleConnectionsMetadata(context.Background(), discord.GetApplicationRoleConnectionsMetadataParams{
	ApplicationID: "1100000000000000080",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetApplicationUserRoleConnection

Consulta o vínculo de cargo do aplicativo associado ao usuário autenticado, trazendo o nome da plataforma e os metadados já gravados.

**Quando usar:** Para verificar se um usuário já tem dados de vínculo de cargo preenchidos para o aplicativo antes de exibir ou sincronizar esse status.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetApplicationUserRoleConnection(ctx context.Context, in GetApplicationUserRoleConnectionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ApplicationID` | `string` | Sim | Aplicação do Discord para a qual a conexão de cargo do usuário será obtida. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador da execução no Composio, o objeto bruto do vínculo de cargo do usuário e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro de validação local se o identificador do aplicativo estiver vazio.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetApplicationUserRoleConnection(context.Background(), discord.GetApplicationUserRoleConnectionParams{
	ApplicationID: "1100000000000000080",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetAutoModerationRule

Lê a configuração completa de uma regra de moderação automática de um servidor, incluindo gatilhos, ações configuradas, canais e cargos isentos.

**Quando usar:** Ao revisar filtros de palavras, proteções contra spam ou exceções de moderação já ativas no servidor antes de propor alterações.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetAutoModerationRule(ctx context.Context, in GetAutoModerationRuleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.RuleID` | `string` | Sim | Snowflake da regra de moderação automática a consultar. |
| `in.GuildID` | `string` | Sim | Servidor onde a regra está cadastrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador do registro no Composio, o JSON bruto com a regra de moderação automática e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro local quando o identificador do servidor ou o identificador da regra não é informado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetAutoModerationRule(context.Background(), discord.GetAutoModerationRuleParams{
	GuildID: "1100000000000000070",
	RuleID:  "1100000000000000090",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetBotGateway

Obtém o endereço de conexão em tempo real do Discord específico para o bot, junto com a contagem recomendada de fragmentos e o limite diário de sessões.

**Quando usar:** Antes de abrir uma conexão WebSocket de eventos ou dimensionar quantos fragmentos o bot precisa para atender todos os servidores.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetBotGateway(ctx context.Context, in GetBotGatewayParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `GetBotGatewayParams` | Sim | Estrutura vazia sem campos obrigatórios, usada apenas para manter a assinatura uniforme da chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador da execução no Composio, o payload bruto com o endereço do gateway e os limites de sessão do bot, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro do Discord se a credencial do bot conectada no Composio estiver inválida, revogada ou temporariamente limitada.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetBotGateway(context.Background(), discord.GetBotGatewayParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetChannel

Consulta os detalhes de um canal ou tópico do Discord, como nome, tipo, categoria pai, permissões sobrescritas e último identificador de mensagem.

**Quando usar:** Para validar se um canal existe, conferir o tipo dele antes de publicar ou ler metadados de um tópico específico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetChannel(ctx context.Context, in GetChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador do canal a ser consultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador do log no Composio, o JSON bruto com os atributos do canal e os metadados HTTP da resposta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro local de validação quando o identificador do canal é deixado em branco.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetChannel(context.Background(), discord.GetChannelParams{
	ChannelID: "1100000000000000100",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetConnectedGuild

Retorna os dados do servidor vinculado diretamente à conta do bot conectada no Composio.

**Quando usar:** Para descobrir rapidamente qual servidor está associado à conexão ativa sem precisar informar o identificador do servidor manualmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetConnectedGuild(ctx context.Context, in GetConnectedGuildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `GetConnectedGuildParams` | Sim | Estrutura vazia sem campos de entrada, pois o servidor é resolvido a partir da conta conectada no Composio. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador da execução no Composio, o JSON bruto com os dados do servidor conectado e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Falha se a conta conectada no Composio não estiver ativa, se o bot tiver sido removido do servidor ou se a API do Discord recusar a credencial.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetConnectedGuild(context.Background(), discord.GetConnectedGuildParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGateway

Consulta o endereço público do gateway WebSocket do Discord sem trazer dados de fragmentação específicos de uma conta de bot.

**Quando usar:** Para descobrir o endereço base de conexão em tempo real do Discord em diagnósticos ou inicializações simples que não precisam de contagem de fragmentos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGateway(ctx context.Context, in GetGatewayParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `GetGatewayParams` | Sim | Estrutura vazia sem parâmetros adicionais, exigida apenas pela assinatura padronizada do método. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador de rastreio no Composio, o objeto bruto contendo o endereço do gateway e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro se houver falha de rede, indisponibilidade temporária do Composio ou resposta inválida da API do Discord.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGateway(context.Background(), discord.GetGatewayParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuild

Recupera as informações gerais de um servidor do Discord, incluindo nome, cargos, recursos habilitados e, opcionalmente, a contagem aproximada de membros e presenças.

**Quando usar:** Para carregar a configuração atual do servidor, listar seus cargos ou exibir indicadores aproximados de tamanho da comunidade.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuild(ctx context.Context, in GetGuildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor a ser consultado. |
| `in.WithCounts` | `*bool` | Não | Quando verdadeiro, inclui na resposta as contagens aproximadas de membros e de usuários online. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador do registro no Composio, o JSON bruto com o objeto do servidor e os metadados HTTP da consulta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro local de validação quando o identificador do servidor não é preenchido.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
withCounts := true
res, _, err := botClient.GetGuild(context.Background(), discord.GetGuildParams{
	GuildID:    "1100000000000000070",
	WithCounts: &withCounts,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildApplicationCommand

Busca a definição de um comando de aplicativo registrado exclusivamente em um servidor específico.

**Quando usar:** Para inspecionar um comando de barra restrito a um único servidor durante testes ou manutenção de comandos locais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildApplicationCommand(ctx context.Context, in GetGuildApplicationCommandParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Servidor onde o comando foi registrado. |
| `in.CommandID` | `string` | Sim | Snowflake do comando cadastrado no servidor. |
| `in.ApplicationID` | `string` | Sim | Snowflake da aplicação dona do comando. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador da execução no Composio, o objeto bruto do comando de servidor e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro local se faltarem o identificador do aplicativo, do servidor ou do comando.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildApplicationCommand(context.Background(), discord.GetGuildApplicationCommandParams{
	ApplicationID: "1100000000000000080",
	GuildID:       "1100000000000000070",
	CommandID:     "1100000000000000110",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildApplicationCommandPermissions

Consulta as regras de permissão aplicadas a um comando específico dentro de um servidor, mostrando quais cargos, canais ou usuários podem executá-lo.

**Quando usar:** Ao auditar quem tem autorização para acionar um comando administrativo do bot em um servidor específico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildApplicationCommandPermissions(ctx context.Context, in GetGuildApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Servidor ao qual as permissões se aplicam. |
| `in.CommandID` | `string` | Sim | Snowflake do comando cujas permissões serão consultadas. |
| `in.ApplicationID` | `string` | Sim | Snowflake da aplicação do Discord. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador de execução no Composio, o JSON bruto com a lista de permissões do comando no servidor e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro local de validação quando o identificador do aplicativo, do servidor ou do comando está vazio.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildApplicationCommandPermissions(context.Background(), discord.GetGuildApplicationCommandPermissionsParams{
	ApplicationID: "1100000000000000080",
	GuildID:       "1100000000000000070",
	CommandID:     "1100000000000000110",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildBan

Consulta o registro de banimento de um usuário específico em um servidor, retornando os dados do usuário e o motivo registrado pela moderação.

**Quando usar:** Para confirmar se uma conta está banida no servidor e verificar o motivo anotado antes de responder a um pedido de revisão ou desbanimento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildBan(ctx context.Context, in GetGuildBanParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserID` | `string` | Sim | Usuário cujos detalhes de banimento serão buscados. |
| `in.GuildID` | `string` | Sim | Servidor onde o banimento foi aplicado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o identificador do log no Composio, o objeto bruto com o motivo do banimento e os dados do usuário, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: Retorna erro local se o identificador do servidor ou o identificador do usuário estiver em branco.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildBan(context.Background(), discord.GetGuildBanParams{
	GuildID: "1100000000000000070",
	UserID:  "1100000000000000905",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildEmoji

Busca os detalhes de um emoji personalizado específico de um servidor do Discord, incluindo nome, criador, animação e cargos autorizados a usá-lo.

**Quando usar:** Ao validar se um emoji personalizado ainda existe no servidor antes de reagir a uma mensagem ou exibir o acervo de emojis em um painel administrativo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildEmoji(ctx context.Context, in GetGuildEmojiParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.EmojiID` | `string` | Sim | Identificador do emoji personalizado a consultar. |
| `in.GuildID` | `string` | Sim | Servidor onde o emoji está hospedado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o identificador de log e os dados JSON do emoji encontrado, a resposta HTTP do Composio e um erro caso a consulta falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildEmoji(ctx, discord.GetGuildEmojiParams{
	GuildID: "123456789012345678",
	EmojiID: "234567890123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildMember

Consulta a ficha de um participante específico em um servidor do Discord, trazendo apelido local, lista de cargos, data de entrada e estado de moderação.

**Quando usar:** Para conferir os cargos atuais de um membro antes de liberar um comando interno, registrar auditoria ou sincronizar permissões com outro sistema.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildMember(ctx context.Context, in GetGuildMemberParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserID` | `string` | Sim | Snowflake do usuário consultado. |
| `in.GuildID` | `string` | Sim | Servidor de onde os dados do membro serão obtidos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o identificador de log e o JSON do membro no servidor, acompanhado da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildMember(ctx, discord.GetGuildMemberParams{
	GuildID: "123456789012345678",
	UserID:  "345678901234567890",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildPreview

Obtém a prévia pública de um servidor pesquisável no Discord, com nome, ícone, descrição, emojis personalizados e contagem aproximada de membros.

**Quando usar:** Para montar um cartão de apresentação de comunidades abertas na descoberta do Discord sem precisar que o bot já esteja instalado no servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildPreview(ctx context.Context, in GetGuildPreviewParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Servidor cuja prévia será consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado contendo o identificador de log e os dados JSON da prévia do servidor, a resposta HTTP do Composio e um erro se a chamada não completar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildPreview(ctx, discord.GetGuildPreviewParams{
	GuildID: "123456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildScheduledEvent

Recupera os dados de um evento agendado em um servidor do Discord, incluindo título, descrição, horário, canal ou local externo e, opcionalmente, o total de interessados.

**Quando usar:** Para verificar o horário atualizado ou o número de pessoas confirmadas em uma live ou encontro antes de disparar lembretes para a comunidade.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildScheduledEvent(ctx context.Context, in GetGuildScheduledEventParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.EventID` | `string` | Sim | Snowflake do evento agendado. |
| `in.GuildID` | `string` | Sim | Servidor onde o evento foi criado. |
| `in.WithUserCount` | `*bool` | Não | Quando verdadeiro, inclui o total de usuários inscritos no evento. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado com o identificador de log e o JSON do evento agendado, junto com a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
withCount := true
res, _, err := botClient.GetGuildScheduledEvent(ctx, discord.GetGuildScheduledEventParams{
	GuildID:       "123456789012345678",
	EventID:       "456789012345678901",
	WithUserCount: &withCount,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildSticker

Busca uma figurinha personalizada cadastrada em um servidor do Discord, retornando nome, descrição, formato do arquivo e etiquetas de sugestão.

**Quando usar:** Ao inspecionar os metadados de uma figurinha do servidor para catalogar ativos visuais ou conferir se ela está liberada antes de incluí-la em uma mensagem.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildSticker(ctx context.Context, in GetGuildStickerParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor dono da figurinha. |
| `in.StickerID` | `string` | Sim | Snowflake da figurinha consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da chamada com o identificador de log e os dados JSON da figurinha, a resposta HTTP do Composio e o erro, se houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildSticker(ctx, discord.GetGuildStickerParams{
	GuildID:   "123456789012345678",
	StickerID: "567890123456789012",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildTemplate

Consulta um modelo de servidor do Discord a partir do código público, devolvendo a estrutura serializada de canais, cargos e configurações básicas.

**Quando usar:** Para revisar a estrutura de canais e cargos de um modelo compartilhado antes de criar um novo servidor a partir dele ou auditar alterações pendentes.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildTemplate(ctx context.Context, in GetGuildTemplateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.TemplateCode` | `string` | Sim | Código único que identifica o modelo de servidor. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado com o identificador de log e o JSON do modelo de servidor, a resposta HTTP do Composio e um erro caso a busca falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildTemplate(ctx, discord.GetGuildTemplateParams{
	TemplateCode: "hgM48av5Q69A",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildVanityURL

Busca o código de convite personalizado do servidor e o contador de usos acumulados.

**Quando usar:** Para acompanhar o desempenho do link próprio de convite do servidor ou exibir o endereço amigável atualizado em páginas de divulgação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildVanityURL(ctx context.Context, in GetGuildVanityURLParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Servidor cuja URL personalizada será lida. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado contendo o identificador de log e o JSON com o código personalizado e o número de usos, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildVanityURL(ctx, discord.GetGuildVanityURLParams{
	GuildID: "123456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildWebhooks

Lista todos os webhooks configurados em um servidor do Discord, preservando os dados de canal e os tokens retornados para administração.

**Quando usar:** Para auditar quais integrações externas publicam nos canais do servidor ou localizar o identificador de um webhook já criado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildWebhooks(ctx context.Context, in GetGuildWebhooksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor cujos webhooks serão retornados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado com o identificador de log e a lista JSON de webhooks do servidor (incluindo os tokens quando presentes), a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildWebhooks(ctx, discord.GetGuildWebhooksParams{
	GuildID: "123456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildWelcomeScreen

Recupera a tela de boas-vindas de um servidor do Discord, com a mensagem de apresentação e os canais destacados para recém-chegados.

**Quando usar:** Para revisar os canais recomendados na entrada da comunidade antes de atualizar textos ou reorganizar a recepção de novos membros.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildWelcomeScreen(ctx context.Context, in GetGuildWelcomeScreenParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor cuja tela de boas-vindas será buscada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado com o identificador de log e o JSON da tela de boas-vindas, acompanhado da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildWelcomeScreen(ctx, discord.GetGuildWelcomeScreenParams{
	GuildID: "123456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildWidget

Obtém os dados JSON públicos do widget do servidor, contendo convite instantâneo, canais visíveis e lista de membros online exibidos no painel incorporável.

**Quando usar:** Para exibir em um site externo quantas pessoas estão ativas no servidor e quais canais de voz estão abertos no momento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildWidget(ctx context.Context, in GetGuildWidgetParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor cujo widget será consultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o identificador de log e o documento JSON do widget do servidor, junto com a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildWidget(ctx, discord.GetGuildWidgetParams{
	GuildID: "123456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildWidgetPNG

Busca a imagem PNG do selo ou banner do widget do servidor no estilo visual escolhido.

**Quando usar:** Para incorporar um distintivo atualizado de presença do servidor em páginas de documentação, portais ou assinaturas digitais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildWidgetPNG(ctx context.Context, in GetGuildWidgetPNGParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Style` | `string` | Não | Estilo visual aplicado à imagem gerada para o widget. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor dono do widget. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado com o identificador de log e os dados da imagem PNG retornados pela ferramenta, a resposta HTTP do Composio e um erro caso ocorra falha.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildWidgetPNG(ctx, discord.GetGuildWidgetPNGParams{
	GuildID: "123456789012345678",
	Style:   "shield",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildWidgetSettings

Consulta as configurações administrativas do widget do servidor, indicando se ele está habilitado e qual canal serve de destino para o convite.

**Quando usar:** Para conferir se o widget está ligado e apontando para o canal correto antes de alterar as configurações ou diagnosticar por que o painel público não carrega.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildWidgetSettings(ctx context.Context, in GetGuildWidgetSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor cujas configurações de widget serão obtidas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado contendo o identificador de log e o JSON das configurações do widget, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildWidgetSettings(ctx, discord.GetGuildWidgetSettingsParams{
	GuildID: "123456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetGuildsOnboarding

Obtém a configuração de integração inicial do servidor, incluindo perguntas de entrada, opções que atribuem cargos e canais padrão para novos membros.

**Quando usar:** Para auditar quais cargos e canais são oferecidos na jornada de entrada da comunidade antes de ajustar o fluxo de recepção.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetGuildsOnboarding(ctx context.Context, in GetGuildsOnboardingParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Servidor cuja configuração de onboarding será consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado com o identificador de log e o JSON completo da integração inicial do servidor, a resposta HTTP do Composio e um erro se falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetGuildsOnboarding(ctx, discord.GetGuildsOnboardingParams{
	GuildID: "123456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetMessage

Busca uma mensagem específica publicada em um canal do servidor, com texto, autor, anexos, componentes e reações, sem alterar o canal nem notificar participantes.

**Quando usar:** Para ler o conteúdo exato de uma mensagem citada em um chamado de moderação, extrair anexos enviados em um canal ou conferir o texto atual antes de editá-lo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetMessage(ctx context.Context, in GetMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Canal onde a mensagem foi publicada. |
| `in.MessageID` | `string` | Sim | Identificador da mensagem a recuperar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o identificador de log e o JSON da mensagem recuperada, acompanhado da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetMessage(ctx, discord.GetMessageParams{
	ChannelID: "678901234567890123",
	MessageID: "789012345678901234",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetMyApplication

Consulta os dados cadastrais da aplicação vinculada ao bot autenticado no Discord, como identificador, nome, descrição e opções de instalação.

**Quando usar:** Para descobrir dinamicamente o identificador da própria aplicação ao registrar comandos globais ou verificar configurações ativas do bot em produção.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetMyApplication(ctx context.Context, in GetMyApplicationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `GetMyApplicationParams` | Sim | Estrutura vazia de parâmetros; a operação usa a identidade da conta de bot conectada no Composio. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado com o identificador de log e o JSON da aplicação do bot, junto com a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetMyApplication(ctx, discord.GetMyApplicationParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetMyOAuth2Application

Obtém os metadados OAuth2 da aplicação associada ao bot, incluindo proprietário ou equipe responsável, políticas e parâmetros de autorização.

**Quando usar:** Para conferir quem detém a aplicação do bot, validar URLs de política de privacidade ou checar a configuração OAuth2 sem abrir o portal de desenvolvedores.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetMyOAuth2Application(ctx context.Context, in GetMyOAuth2ApplicationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `GetMyOAuth2ApplicationParams` | Sim | Estrutura vazia de parâmetros; nenhum campo adicional é exigido para consultar a aplicação vinculada ao bot. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado contendo o identificador de log e o JSON da aplicação OAuth2, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetMyOAuth2Application(ctx, discord.GetMyOAuth2ApplicationParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetOriginalWebhookMessage

Recupera a mensagem inicial publicada por um webhook ou resposta de interação usando o identificador e o token do webhook, com suporte opcional a mensagens dentro de um tópico.

**Quando usar:** Para consultar o estado atual da primeira resposta enviada por uma interação ou webhook antes de atualizá-la ou remover componentes interativos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetOriginalWebhookMessage(ctx context.Context, in GetOriginalWebhookMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ThreadID` | `string` | Não | Thread onde a mensagem original foi postada, quando aplicável. |
| `in.WebhookID` | `string` | Sim | Identificador do webhook ou da aplicação. |
| `in.WebhookToken` | `string` | Sim | Token secreto do webhook ou da interação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o identificador de log e o JSON da mensagem original, a resposta HTTP do Composio e um erro caso a busca não tenha sucesso.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetOriginalWebhookMessage(ctx, discord.GetOriginalWebhookMessageParams{
	WebhookID:    "890123456789012345",
	WebhookToken: "token-webhook-exemplo",
	ThreadID:     "901234567890123456",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetPublicKeys

Busca o conjunto de chaves públicas OAuth2 disponibilizadas pelo Discord para verificação criptográfica de tokens emitidos pela plataforma.

**Quando usar:** Para carregar ou renovar o cache local de chaves públicas usado na validação de tokens OAuth2 recebidos de integrações com o Discord.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetPublicKeys(ctx context.Context, in GetPublicKeysParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `GetPublicKeysParams` | Sim | Estrutura vazia de parâmetros; a consulta não requer identificadores nem filtros. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado com o identificador de log e o JSON das chaves públicas OAuth2, acompanhado da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetPublicKeys(ctx, discord.GetPublicKeysParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetStageInstance

Consulta a sessão ativa de um canal de palco do servidor, trazendo o tema exibido ao público, o nível de privacidade e eventual evento agendado vinculado.

**Quando usar:** Para checar se há uma transmissão de áudio em andamento em um canal de palco e qual assunto está anunciado antes de atualizar o tema ou encerrar a sessão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetStageInstance(ctx context.Context, in GetStageInstanceParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Snowflake do canal de palco consultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o identificador de log e o JSON da sessão ativa do canal de palco, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetStageInstance(ctx, discord.GetStageInstanceParams{
	ChannelID: "678901234567890123",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetSticker

Busca os detalhes de uma figurinha do Discord pelo identificador global, seja de pacotes oficiais ou de servidores acessíveis ao bot.

**Quando usar:** Para resolver o nome, a descrição e o formato de uma figurinha referenciada em uma mensagem recebida sem precisar saber de qual servidor ela veio.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetSticker(ctx context.Context, in GetStickerParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.StickerID` | `string` | Sim | Snowflake da figurinha a consultar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado com o identificador de log e o JSON da figurinha encontrada, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetSticker(ctx, discord.GetStickerParams{
	StickerID: "567890123456789012",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetThreadMember

Verifica a participação de um usuário em um tópico específico de canal, informando a data de entrada e, opcionalmente, os dados completos de membro no servidor.

**Quando usar:** Para confirmar se um participante já entrou em um tópico de atendimento ou discussão antes de adicioná-lo ou mencionar seu perfil.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetThreadMember(ctx context.Context, in GetThreadMemberParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserID` | `string` | Sim | Usuário cuja participação na thread será verificada. |
| `in.ChannelID` | `string` | Sim | Identificador da thread. |
| `in.WithMember` | `*bool` | Não | Quando verdadeiro, inclui o objeto completo do membro no servidor. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado com o identificador de log e o JSON da participação no tópico, a resposta HTTP do Composio e um erro caso a consulta falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
withMember := true
res, _, err := botClient.GetThreadMember(ctx, discord.GetThreadMemberParams{
	ChannelID:  "901234567890123456",
	UserID:     "345678901234567890",
	WithMember: &withMember,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetUser

Consulta o perfil público de uma conta do Discord pelo identificador de usuário, retornando nome de usuário, nome global, avatar e distintivos públicos.

**Quando usar:** Para resolver quem é o dono de um identificador de usuário salvo em registros externos, mesmo quando a pessoa não está em um servidor específico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetUser(ctx context.Context, in GetUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserID` | `string` | Sim | Snowflake do usuário a buscar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o identificador de log e o JSON do perfil público do usuário, a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetUser(ctx, discord.GetUserParams{
	UserID: "345678901234567890",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetWebhook

Busca os dados de configuração de um webhook pelo identificador usando a autenticação do bot, preservando o token no retorno para gestão do canal.

**Quando usar:** Para inspecionar o canal de destino, o nome e o token de um webhook já cadastrado quando o bot possui permissão administrativa no servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetWebhook(ctx context.Context, in GetWebhookParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.WebhookID` | `string` | Sim | Webhook do Discord que será consultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Retorna o resultado contendo o identificador de log e o JSON do webhook (com o token preservado), acompanhado da resposta HTTP do Composio e de eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetWebhook(ctx, discord.GetWebhookParams{
	WebhookID: "890123456789012345",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetWebhookByToken

Consulta os dados de um webhook diretamente pelo identificador e pelo token secreto, sem exigir permissão administrativa do bot no servidor.

**Quando usar:** Para validar se um par de identificador e token de webhook salvo em configuração externa continua ativo e descobrir a qual canal ele pertence.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetWebhookByToken(ctx context.Context, in GetWebhookByTokenParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.WebhookID` | `string` | Sim | Identificador do webhook do Discord. |
| `in.WebhookToken` | `string` | Sim | Token secreto que autentica a leitura do webhook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado com o identificador de log e o JSON do webhook (mantendo o token retornado), a resposta HTTP do Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetWebhookByToken(ctx, discord.GetWebhookByTokenParams{
	WebhookID:    "890123456789012345",
	WebhookToken: "token-webhook-exemplo",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.GetWebhookMessage

Busca uma mensagem específica publicada por um webhook usando o identificador da mensagem, o identificador do webhook e o token secreto, aceitando também o identificador do tópico quando aplicável.

**Quando usar:** Para conferir o texto ou os anexos de uma notificação já publicada por um webhook antes de editá-la ou confirmar se ela ainda está visível no canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) GetWebhookMessage(ctx context.Context, in GetWebhookMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ThreadID` | `string` | Não | Thread onde a mensagem está localizada, caso pertença a uma. |
| `in.MessageID` | `string` | Sim | Identificador da mensagem enviada pelo webhook. |
| `in.WebhookID` | `string` | Sim | Identificador do webhook remetente. |
| `in.WebhookToken` | `string` | Sim | Token secreto do webhook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o identificador de log e o JSON da mensagem enviada pelo webhook, a resposta HTTP do Composio e um erro caso a consulta falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.GetWebhookMessage(ctx, discord.GetWebhookMessageParams{
	WebhookID:    "890123456789012345",
	WebhookToken: "token-webhook-exemplo",
	MessageID:    "789012345678901234",
	ThreadID:     "901234567890123456",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.InviteResolve

Consulta os dados de um convite do Discord a partir do código, incluindo informações do servidor e do canal de destino, além de contagens aproximadas e data de expiração quando solicitadas.

**Quando usar:** Antes de aceitar, registrar ou validar um link de convite recebido por uma integração, para saber a qual servidor ele aponta e se ainda está ativo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) InviteResolve(ctx context.Context, in InviteResolveParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.InviteCode` | `string` | Sim | Código único do convite a ser resolvido. |
| `in.WithCounts` | `*bool` | Não | Quando verdadeiro, solicita a contagem aproximada de membros e usuários online. |
| `in.WithExpiration` | `*bool` | Não | Quando verdadeiro, inclui a data de expiração do convite na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da consulta com o registro de execução e o JSON retornado pelo Discord, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
withCounts := true
withExpiration := true
res, _, err := botClient.InviteResolve(ctx, discord.InviteResolveParams{
	InviteCode:     "comunidade-aberta",
	WithCounts:     &withCounts,
	WithExpiration: &withExpiration,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.InviteRevoke

Revoga imediatamente um convite do Discord pelo código, inutilizando o link de forma definitiva para que ninguém mais entre no servidor por ele.

**Quando usar:** Para encerrar um convite temporário após uma campanha ou cortar o acesso por um link vazado em canais externos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) InviteRevoke(ctx context.Context, in InviteRevokeParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.InviteCode` | `string` | Sim | Código único do convite que será invalidado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da revogação com o registro de execução e os dados finais do convite removido, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.InviteRevoke(ctx, discord.InviteRevokeParams{
	InviteCode: "convite-temporario",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.JoinThread

Faz o bot entrar em um tópico já existente de um canal do Discord para acompanhar e responder às mensagens daquela conversa.

**Quando usar:** Ao receber o identificador de um tópico criado por membros e precisar que o bot passe a participar dele para atendimento ou moderação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) JoinThread(ctx context.Context, in JoinThreadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador da thread em que o bot deve ingressar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da operação com o registro de execução, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.JoinThread(ctx, discord.JoinThreadParams{
	ChannelID: "112233445566778899",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.KickMember

Expulsa um membro de um servidor do Discord, retirando o acesso imediatamente sem aplicar banimento permanente; a pessoa ainda pode voltar caso receba um novo convite.

**Quando usar:** Em rotinas de moderação que precisam remover uma conta do servidor após aviso ou descumprimento de regras, mantendo a possibilidade de retorno futuro.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) KickMember(ctx context.Context, req KickMemberRequest) (ActionResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.GuildID` | `string` | Sim | Snowflake obrigatório do servidor de onde o membro será removido. |
| `req.UserID` | `string` | Sim | Snowflake obrigatório do usuário que será expulso. |
| `req.Confirm` | `bool` | Não | Precisa ser verdadeiro para autorizar a expulsão do membro. |

**Retorno:** `(ActionResult, error)`. Devolve o resultado da moderação contendo o registro de execução e o JSON bruto devolvido pelo Discord, além de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução gerado pelo Composio. |
| `Raw` | `json.RawMessage` | Corpo JSON original retornado pela chamada, sem alterações. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, err := botClient.KickMember(ctx, discord.KickMemberRequest{
	GuildID: "112233445566778899",
	UserID:  "998877665544332211",
	Confirm: true,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.LeaveGuild

Retira o bot de forma definitiva de um servidor do Discord, encerrando imediatamente seu acesso aos canais e mensagens até que um administrador o convide outra vez.

**Quando usar:** No desligamento de uma integração de cliente ou na limpeza de servidores de teste dos quais o bot precisa sair.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) LeaveGuild(ctx context.Context, in LeaveGuildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador do servidor do qual o bot deve se desconectar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da saída com o registro de execução, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.LeaveGuild(ctx, discord.LeaveGuildParams{
	GuildID: "112233445566778899",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.LeaveThread

Remove o bot de um tópico de canal no Discord, interrompendo sua participação naquela conversa até que ele volte a entrar ou seja mencionado.

**Quando usar:** Ao concluir o atendimento ou a automação em um tópico e querer liberar o bot sem arquivar ou apagar a discussão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) LeaveThread(ctx context.Context, in LeaveThreadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador da thread que o bot vai deixar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da saída do tópico com o registro de execução, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.LeaveThread(ctx, discord.LeaveThreadParams{
	ChannelID: "112233445566778899",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListApplicationCommands

Lista os comandos globais cadastrados para uma aplicação do Discord, com opção de incluir os dicionários completos de tradução de cada comando.

**Quando usar:** Para conferir quais comandos globais já estão publicados antes de sincronizar novas definições ou remover comandos antigos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListApplicationCommands(ctx context.Context, in ListApplicationCommandsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ApplicationID` | `string` | Sim | Snowflake da aplicação do Discord dona dos comandos. |
| `in.WithLocalizations` | `*bool` | Não | Define se os dicionários completos de tradução acompanham cada comando retornado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON contendo a lista de comandos globais, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
withLocalizations := true
res, _, err := botClient.ListApplicationCommands(ctx, discord.ListApplicationCommandsParams{
	ApplicationID:     "223344120000000001",
	WithLocalizations: &withLocalizations,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListAutoModerationRules

Lista todas as regras de moderação automática configuradas em um servidor do Discord.

**Quando usar:** Em auditorias de segurança ou painéis administrativos que exibem os filtros ativos de palavras, spam e menções do servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListAutoModerationRules(ctx context.Context, in ListAutoModerationRulesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor cujas regras de moderação automática serão consultadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON das regras de moderação automática, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListAutoModerationRules(ctx, discord.ListAutoModerationRulesParams{
	GuildID: "112233445566778899",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListChannelInvites

Lista todos os convites ativos criados especificamente para um canal do Discord.

**Quando usar:** Para verificar quais links de entrada apontam para um canal de boas-vindas ou de suporte antes de revogar convites antigos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListChannelInvites(ctx context.Context, in ListChannelInvitesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador do canal cujos convites serão listados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON dos convites do canal, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListChannelInvites(ctx, discord.ListChannelInvitesParams{
	ChannelID: "33441200000000011",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListChannelWebhooks

Lista os webhooks existentes em um canal do Discord.

**Quando usar:** Ao revisar integrações que publicam avisos automáticos em um canal ou antes de criar um novo webhook para evitar duplicidade.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListChannelWebhooks(ctx context.Context, in ListChannelWebhooksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador do canal do Discord onde os webhooks estão cadastrados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON dos webhooks do canal, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListChannelWebhooks(ctx, discord.ListChannelWebhooksParams{
	ChannelID: "33441200000000011",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListChannels

Retorna todos os canais de um servidor do Discord em lista estruturada com identificador, nome, tipo, categoria e posição; se nenhum servidor for informado, descobre antes o servidor conectado ao bot.

**Quando usar:** Para popular seletores de canal, localizar um canal pelo nome ou mapear categorias sem precisar decodificar o JSON bruto manualmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListChannels(ctx context.Context, req ListChannelsRequest) (ChannelListResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.GuildID` | `string` | Não | Snowflake do servidor alvo; quando fica vazio, o atalho descobre antes o servidor conectado do bot. |

**Retorno:** `(ChannelListResult, error)`. Devolve o identificador do servidor consultado, a lista estruturada de canais, os registros de execução e os dados brutos em JSON de cada etapa, além de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `GuildID` | `string` | Snowflake do servidor consultado. |
| `Channels` | `[]Channel` | Canais devolvidos pela listagem do servidor. |
| `LogIDs` | `[]string` | Logs de execução do Composio na ordem das chamadas. |
| `Raws` | `[]json.RawMessage` | Payloads JSON brutos recebidos na ordem das chamadas. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, err := botClient.ListChannels(ctx, discord.ListChannelsRequest{
	GuildID: "112233445566778899",
})
if err != nil {
	return err
}
fmt.Println(res.GuildID, len(res.Channels))
```

### BotClient.ListGuildApplicationCommandPermissions

Lista as regras de permissão aplicadas aos comandos de uma aplicação dentro de um servidor específico do Discord.

**Quando usar:** Para conferir quais cargos, membros ou canais podem executar comandos de barra do bot em determinado servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildApplicationCommandPermissions(ctx context.Context, in ListGuildApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor onde as permissões dos comandos serão consultadas. |
| `in.ApplicationID` | `string` | Sim | Snowflake da aplicação do Discord registrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON das permissões de comandos do servidor, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListGuildApplicationCommandPermissions(ctx, discord.ListGuildApplicationCommandPermissionsParams{
	GuildID:       "112233445566778899",
	ApplicationID: "223344120000000001",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListGuildApplicationCommands

Lista os comandos de uma aplicação registrados exclusivamente em um servidor do Discord, com opção de incluir todas as traduções.

**Quando usar:** Durante testes em um servidor de homologação ou para inspecionar comandos específicos de um único servidor antes de atualizá-los.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildApplicationCommands(ctx context.Context, in ListGuildApplicationCommandsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor cujos comandos serão listados. |
| `in.ApplicationID` | `string` | Sim | Snowflake da aplicação dona dos comandos. |
| `in.WithLocalizations` | `*bool` | Não | Indica se os objetos de comando devem trazer os mapas completos de tradução. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON dos comandos do servidor, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
withLocalizations := false
res, _, err := botClient.ListGuildApplicationCommands(ctx, discord.ListGuildApplicationCommandsParams{
	GuildID:           "112233445566778899",
	ApplicationID:     "223344120000000001",
	WithLocalizations: &withLocalizations,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListGuildAuditLogEntries

Consulta os registros de auditoria de um servidor do Discord, permitindo filtrar por autor, tipo de ação e paginar resultados.

**Quando usar:** Para investigar quem alterou cargos, removeu canais, expulsou membros ou mudou configurações do servidor em um período recente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildAuditLogEntries(ctx context.Context, in ListGuildAuditLogEntriesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.After` | `string` | Não | Identificador de registro usado como cursor para avançar na paginação. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de entradas devolvidas na consulta, entre 1 e 100. |
| `in.Before` | `string` | Não | Identificador de registro usado como cursor para voltar na paginação. |
| `in.UserID` | `string` | Não | Identificador do usuário responsável pelas ações para restringir o resultado. |
| `in.GuildID` | `string` | Sim | Identificador do servidor cujo histórico de auditoria será lido. |
| `in.ActionType` | `*int64` | Não | Código numérico de evento usado para filtrar o tipo de ação registrada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON das entradas de auditoria, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
limit := int64(25)
res, _, err := botClient.ListGuildAuditLogEntries(ctx, discord.ListGuildAuditLogEntriesParams{
	GuildID: "112233445566778899",
	Limit:   &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListGuildBans

Lista as contas banidas de um servidor do Discord, com suporte a paginação por identificador de usuário e limite por página.

**Quando usar:** Para revisar punições aplicadas, montar relatórios de moderação ou localizar um usuário antes de remover um banimento.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildBans(ctx context.Context, in ListGuildBansParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.After` | `string` | Não | Identificador de usuário a partir do qual os próximos banimentos são buscados. |
| `in.Limit` | `*int64` | Não | Limite de banimentos retornados por chamada, entre 1 e 1000. |
| `in.Before` | `string` | Não | Identificador de usuário anterior ao qual os banimentos são buscados. |
| `in.GuildID` | `string` | Sim | Identificador do servidor cuja lista de banimentos será consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON da lista de banimentos e motivos, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
limit := int64(50)
res, _, err := botClient.ListGuildBans(ctx, discord.ListGuildBansParams{
	GuildID: "112233445566778899",
	Limit:   &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListGuildChannels

Obtém diretamente do Discord a lista bruta de todos os canais de um servidor.

**Quando usar:** Se a aplicação precisar inspecionar campos completos retornados pela API do Discord que não entram no resumo simplificado de canais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildChannels(ctx context.Context, in ListGuildChannelsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador do servidor cujos canais serão devolvidos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON completo dos canais do servidor, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListGuildChannels(ctx, discord.ListGuildChannelsParams{
	GuildID: "112233445566778899",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListGuildEmojis

Lista os emojis personalizados cadastrados em um servidor do Discord.

**Quando usar:** Para descobrir os nomes e identificadores dos emojis do servidor antes de reagir a mensagens ou exibir opções em um formulário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildEmojis(ctx context.Context, in ListGuildEmojisParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor do qual os emojis serão consultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON dos emojis do servidor, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListGuildEmojis(ctx, discord.ListGuildEmojisParams{
	GuildID: "112233445566778899",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListGuildIntegrations

Lista as integrações externas vinculadas a um servidor do Discord.

**Quando usar:** Para auditar conexões ativas com plataformas de transmissão, bots ou serviços de assinatura sincronizados ao servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildIntegrations(ctx context.Context, in ListGuildIntegrationsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador do servidor cujas integrações serão listadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON das integrações do servidor, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListGuildIntegrations(ctx, discord.ListGuildIntegrationsParams{
	GuildID: "112233445566778899",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListGuildInvites

Lista todos os convites ativos disponíveis em um servidor do Discord, incluindo contagem de usos e canal de destino.

**Quando usar:** Para acompanhar de onde chegam os novos membros ou identificar links sem expiração que precisam ser encerrados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildInvites(ctx context.Context, in ListGuildInvitesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador do servidor onde os convites ativos serão consultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON de todos os convites do servidor, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListGuildInvites(ctx, discord.ListGuildInvitesParams{
	GuildID: "112233445566778899",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListGuildMembers

Lista os membros de um servidor do Discord com paginação por identificador de usuário e controle da quantidade por página.

**Quando usar:** Para sincronizar cadastros, verificar cargos atribuídos aos participantes ou percorrer a base de membros em lotes.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildMembers(ctx context.Context, in ListGuildMembersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.After` | `string` | Não | Identificador de usuário usado para paginar, trazendo apenas membros com identificador maior. |
| `in.Limit` | `*int64` | Não | Número máximo de membros retornados na página, de 1 a 1000. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor cujos membros serão buscados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON dos membros retornados, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
limit := int64(100)
res, _, err := botClient.ListGuildMembers(ctx, discord.ListGuildMembersParams{
	GuildID: "112233445566778899",
	Limit:   &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListGuildRoles

Lista todos os cargos cadastrados em um servidor do Discord, com nome, cor, posição na hierarquia e permissões.

**Quando usar:** Antes de atribuir ou remover um cargo de um membro, ou ao revisar a estrutura de acessos do servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildRoles(ctx context.Context, in ListGuildRolesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor de onde os cargos serão recuperados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON com os cargos do servidor, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListGuildRoles(ctx, discord.ListGuildRolesParams{
	GuildID: "112233445566778899",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListGuildScheduledEventUsers

Lista os usuários interessados ou inscritos em um evento agendado de um servidor do Discord, com paginação e opção de trazer os dados de membro.

**Quando usar:** Para levantar a lista de presença prevista de uma aula, encontro ou transmissão marcada no servidor e enviar lembretes segmentados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildScheduledEventUsers(ctx context.Context, in ListGuildScheduledEventUsersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.After` | `string` | Não | Cursor de paginação para trazer usuários com identificador posterior a este valor. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de participantes devolvidos por chamada, entre 1 e 100. |
| `in.Before` | `string` | Não | Cursor de paginação para trazer usuários com identificador anterior a este valor. |
| `in.EventID` | `string` | Sim | Snowflake do evento agendado no servidor. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor dono do evento. |
| `in.WithMember` | `*bool` | Não | Quando verdadeiro, anexa os dados de membro do servidor para cada usuário listado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON dos participantes do evento, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
limit := int64(50)
withMember := true
res, _, err := botClient.ListGuildScheduledEventUsers(ctx, discord.ListGuildScheduledEventUsersParams{
	GuildID:    "112233445566778899",
	EventID:    "44120000000001122",
	Limit:      &limit,
	WithMember: &withMember,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListGuildScheduledEvents

Lista os eventos agendados de um servidor do Discord, podendo incluir a contagem de pessoas interessadas em cada programação.

**Quando usar:** Para exibir a agenda da comunidade em um portal externo ou acompanhar os próximos encontros marcados no servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildScheduledEvents(ctx context.Context, in ListGuildScheduledEventsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor cujos eventos agendados serão buscados. |
| `in.WithUserCount` | `*bool` | Não | Quando verdadeiro, inclui o total de usuários interessados em cada evento. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON dos eventos agendados, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
withUserCount := true
res, _, err := botClient.ListGuildScheduledEvents(ctx, discord.ListGuildScheduledEventsParams{
	GuildID:       "112233445566778899",
	WithUserCount: &withUserCount,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListGuildStickers

Lista as figurinhas personalizadas cadastradas em um servidor do Discord.

**Quando usar:** Para consultar os identificadores e metadados das figurinhas próprias do servidor antes de usá-las em mensagens ou revisar o acervo visual.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildStickers(ctx context.Context, in ListGuildStickersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor onde as figurinhas estão cadastradas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON das figurinhas do servidor, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListGuildStickers(ctx, discord.ListGuildStickersParams{
	GuildID: "112233445566778899",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListGuildTemplates

Lista os modelos de servidor salvos em um servidor do Discord, usados para replicar a estrutura de canais e cargos.

**Quando usar:** Para conferir se já existe um modelo sincronizado do servidor antes de criar, atualizar ou compartilhar um novo modelo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildTemplates(ctx context.Context, in ListGuildTemplatesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador do servidor cujos modelos serão consultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado com o registro de execução e o JSON dos modelos de servidor, a resposta da chamada ao Composio e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListGuildTemplates(ctx, discord.ListGuildTemplatesParams{
	GuildID: "112233445566778899",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.ListGuildVoiceRegions

Consulta as regiões de voz liberadas para um servidor específico do Discord, incluindo opções exclusivas habilitadas para aquele servidor.

**Quando usar:** Antes de criar ou ajustar um canal de voz quando você precisa oferecer apenas regiões realmente disponíveis para aquele servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListGuildVoiceRegions(ctx context.Context, in ListGuildVoiceRegionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador do servidor para o qual as regiões de voz serão verificadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o bloco JSON com a lista de regiões de voz do servidor, o identificador de registro da execução e a resposta HTTP recebida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a consulta, em geral porque o servidor não existe ou o bot não faz parte dele. Confirme o identificador do servidor e o acesso do bot.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListGuildVoiceRegions(ctx, discord.ListGuildVoiceRegionsParams{
	GuildID: "123456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.ListMessageReactionsByEmoji

Lista os usuários que reagiram com um determinado emoji em uma mensagem de um canal do Discord, com suporte a paginação.

**Quando usar:** Para apurar votos em enquetes por reação, registrar confirmações de presença ou conceder cargos com base em quem clicou em um emoji.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListMessageReactionsByEmoji(ctx context.Context, in ListMessageReactionsByEmojiParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.After` | `string` | Não | Identificador de usuário usado para continuar a paginação adiante. |
| `in.Emoji` | `string` | Sim | Símbolo Unicode ou identificador personalizado da reação que será consultada. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de usuários retornados, de 1 a 100, com padrão 25. |
| `in.ChannelID` | `string` | Sim | Identificador do canal onde a mensagem foi publicada. |
| `in.MessageID` | `string` | Sim | Identificador da mensagem cujas reações serão lidas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega a relação de usuários em JSON, o identificador de registro da execução e a resposta HTTP da consulta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord não encontrou o canal, a mensagem ou o emoji informado, ou o bot não tem permissão para ler o histórico daquele canal.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
limit := int64(50)
res, _, err := botClient.ListMessageReactionsByEmoji(ctx, discord.ListMessageReactionsByEmojiParams{
	ChannelID: "223456789012345678",
	MessageID: "323456789012345678",
	Emoji:     "👍",
	Limit:     &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.ListMessages

Busca uma única página de mensagens de um canal do Discord, permitindo navegar antes, depois ou em torno de uma mensagem de referência.

**Quando usar:** Quando você quer buscar apenas uma janela pontual de mensagens recentes ou controlar manualmente a paginação sem percorrer várias páginas de uma vez.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListMessages(ctx context.Context, in ListMessagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.After` | `string` | Não | Identificador de mensagem para paginar em direção às mensagens mais recentes. |
| `in.Limit` | `*int64` | Não | Limite de mensagens por resposta, entre 1 e 100, com padrão 50. |
| `in.Around` | `string` | Não | Identificador de mensagem usado como ponto central da janela de busca. |
| `in.Before` | `string` | Não | Identificador de mensagem para paginar em direção às mensagens mais antigas. |
| `in.ChannelID` | `string` | Sim | Identificador do canal do Discord de onde as mensagens serão lidas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o payload JSON com as mensagens da página solicitada, o identificador de registro da chamada e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O canal não foi localizado ou o bot não possui permissão para visualizar o canal e ler o histórico de mensagens.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
limit := int64(25)
res, _, err := botClient.ListMessages(ctx, discord.ListMessagesParams{
	ChannelID: "223456789012345678",
	Limit:     &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.ListMyGuilds

Lista os servidores em que o bot está conectado, com opção de paginação e contagem aproximada de membros. Operação marcada como obsoleta na integração, que recomenda consultar diretamente o servidor conectado.

**Quando usar:** Apenas para manter compatibilidade com fluxos legados que ainda dependem da listagem de servidores do bot; em integrações novas, prefira consultar o servidor conectado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListMyGuilds(ctx context.Context, in ListMyGuildsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.After` | `string` | Não | Snowflake de servidor usado para paginar para frente. |
| `in.Limit` | `*int64` | Não | Número máximo de servidores devolvidos por chamada, entre 1 e 200. |
| `in.Before` | `string` | Não | Snowflake de servidor usado para paginar para trás. |
| `in.WithCounts` | `*bool` | Não | Define se a resposta inclui contagens aproximadas de membros e usuários online. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o JSON com os servidores retornados, o identificador de registro da execução e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord rejeitou a listagem ou a conta do bot não está autorizada para essa consulta no momento.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
limit := int64(20)
withCounts := true
res, _, err := botClient.ListMyGuilds(ctx, discord.ListMyGuildsParams{
	Limit:      &limit,
	WithCounts: &withCounts,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.ListMyPrivateArchivedThreads

Recupera as threads privadas arquivadas de um canal nas quais o próprio bot participou, com filtro opcional de limite e ponto de corte.

**Quando usar:** Para auditar atendimentos encerrados ou localizar conversas privadas antigas em que o bot atuou sem precisar de permissão ampla de gerenciamento de threads.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListMyPrivateArchivedThreads(ctx context.Context, in ListMyPrivateArchivedThreadsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Máximo de threads devolvidas na chamada, entre 1 e 100. |
| `in.Before` | `string` | Não | Carimbo ISO 8601 ou identificador de thread usado como limite superior da busca. |
| `in.ChannelID` | `string` | Sim | Identificador do canal pai onde ficam as threads privadas arquivadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega os dados JSON das threads privadas arquivadas acessíveis ao bot, o identificador de registro da execução e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O canal informado não aceita threads ou o bot perdeu acesso de leitura ao canal.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
limit := int64(20)
res, _, err := botClient.ListMyPrivateArchivedThreads(ctx, discord.ListMyPrivateArchivedThreadsParams{
	ChannelID: "223456789012345678",
	Limit:     &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.ListPinnedMessages

Lista todas as mensagens atualmente fixadas em um canal do Discord.

**Quando usar:** Para ler regras fixadas, avisos permanentes ou verificar quantos espaços de fixação ainda restam livres no canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListPinnedMessages(ctx context.Context, in ListPinnedMessagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador do canal do Discord cujas mensagens fixadas serão consultadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega a lista de mensagens fixadas em JSON, o identificador de registro da chamada e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O canal não existe ou o bot não tem acesso para consultar as mensagens fixadas nele.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListPinnedMessages(ctx, discord.ListPinnedMessagesParams{
	ChannelID: "223456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.ListPrivateArchivedThreads

Lista todas as threads privadas arquivadas de um canal do Discord, mesmo aquelas em que o bot não entrou, exigindo permissão de gerenciamento de threads.

**Quando usar:** Em rotinas de moderação, arquivo ou auditoria que precisam enxergar todo o histórico de threads privadas encerradas em um canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListPrivateArchivedThreads(ctx context.Context, in ListPrivateArchivedThreadsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de threads retornadas, entre 1 e 100. |
| `in.Before` | `string` | Não | Data ISO 8601 ou identificador de thread para limitar os resultados anteriores. |
| `in.ChannelID` | `string` | Sim | Identificador do canal pai onde estão as threads privadas arquivadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o conjunto de threads privadas arquivadas em JSON, o identificador de registro da execução e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O bot não possui permissão de gerenciamento de threads no canal ou o identificador do canal é inválido.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
limit := int64(30)
res, _, err := botClient.ListPrivateArchivedThreads(ctx, discord.ListPrivateArchivedThreadsParams{
	ChannelID: "223456789012345678",
	Limit:     &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.ListPublicArchivedThreads

Lista as threads públicas arquivadas de um canal do Discord, com suporte a paginação por data ou identificador.

**Quando usar:** Para indexar discussões antigas de um canal ou fórum, gerar relatórios de suporte ou reabrir tópicos arquivados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListPublicArchivedThreads(ctx context.Context, in ListPublicArchivedThreadsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de threads devolvidas por página, entre 1 e 100. |
| `in.Before` | `string` | Não | Data ISO 8601 ou identificador de thread usado para paginar para trás. |
| `in.ChannelID` | `string` | Sim | Identificador do canal pai onde ficam as threads públicas arquivadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega os registros JSON das threads públicas arquivadas, o identificador de registro da execução e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O canal informado não existe, não suporta threads públicas ou está fora do alcance das permissões do bot.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
limit := int64(30)
res, _, err := botClient.ListPublicArchivedThreads(ctx, discord.ListPublicArchivedThreadsParams{
	ChannelID: "223456789012345678",
	Limit:     &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.ListStickerPacks

Consulta o catálogo global de pacotes de figurinhas padrão disponibilizados pelo Discord.

**Quando usar:** Ao montar uma interface ou automação que precisa descobrir quais figurinhas padrão existem na plataforma antes de referenciá-las.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListStickerPacks(ctx context.Context, in ListStickerPacksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `ListStickerPacksParams` | Sim | Estrutura de entrada vazia exigida pela assinatura da chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o JSON com os pacotes de figurinhas disponíveis, o identificador de registro da chamada e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListStickerPacks(ctx, discord.ListStickerPacksParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.ListThreadMembers

Lista os participantes vinculados a uma thread do Discord, podendo trazer os dados completos de cada membro no servidor.

**Quando usar:** Para verificar quem ainda acompanha um tópico ativo, auditar participantes de um incidente ou sincronizar membros de uma discussão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListThreadMembers(ctx context.Context, in ListThreadMembersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.After` | `string` | Não | Identificador de usuário a partir do qual os demais participantes são buscados. |
| `in.Limit` | `*int64` | Não | Número máximo de membros da thread retornados, entre 1 e 100. |
| `in.ChannelID` | `string` | Sim | Identificador da thread cujos membros serão listados. |
| `in.WithMember` | `*bool` | Não | Quando verdadeiro, inclui o objeto completo de membro do servidor para cada participante. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega a lista de participantes em JSON, o identificador de registro da execução e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A thread não foi encontrada ou o bot não tem acesso de leitura ao canal pai ou à thread privada.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
limit := int64(50)
withMember := true
res, _, err := botClient.ListThreadMembers(ctx, discord.ListThreadMembersParams{
	ChannelID:  "423456789012345678",
	Limit:      &limit,
	WithMember: &withMember,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.ListVoiceRegions

Retorna a lista geral de regiões de voz suportadas pelo Discord para configuração de canais.

**Quando usar:** Quando você precisa montar uma lista global de regiões de voz sem depender de um servidor específico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ListVoiceRegions(ctx context.Context, in ListVoiceRegionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `ListVoiceRegionsParams` | Sim | Estrutura de entrada vazia exigida pela assinatura da chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o JSON com todas as regiões de voz disponíveis, o identificador de registro da execução e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ListVoiceRegions(ctx, discord.ListVoiceRegionsParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.OpenThread

Abre uma nova thread em um canal do Discord ou acoplada a uma mensagem existente, validando regras de tipo e limites antes do envio. Threads públicas e de fórum ficam visíveis a todos com acesso ao canal, enquanto threads privadas ficam restritas a convidados e moderadores.

**Quando usar:** Sempre que você quiser iniciar um tópico dedicado a um assunto, atendimento ou publicação de fórum com validação prévia dos parâmetros e sem criar duplicidade por retentativa automática.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) OpenThread(ctx context.Context, req CreateThreadRequest) (ThreadResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.ChannelID` | `string` | Sim | Snowflake do canal pai, obrigatório. |
| `req.Name` | `string` | Não | Título da thread, obrigatório, entre 1 e 100 pontos de código Unicode. |
| `req.MessageID` | `string` | Não | Quando preenchido, abre a thread a partir desta mensagem e exclui Type, Invitable, AppliedTags e InitialMessage. |
| `req.Type` | `int` | Não | Tipo da thread quando MessageID está vazio: 10 anúncios, 11 pública ou 12 privada. |
| `req.AutoArchiveMinutes` | `int` | Não | Minutos de inatividade até arquivar (60, 1440, 4320 ou 10080); zero mantém o padrão do canal. |
| `req.SlowmodeSeconds` | `*int64` | Não | Segundos de espera entre mensagens por usuário (0 a 21600); nil omite o campo. |
| `req.Invitable` | `*bool` | Não | Autoriza não moderadores a convidar pessoas; aceito apenas em threads privadas (tipo 12). |
| `req.AppliedTags` | `[]string` | Não | Snowflakes de etiquetas em canais de fórum ou mídia; válido apenas quando MessageID está vazio. |
| `req.InitialMessage.Content` | `string` | Não | Texto da mensagem de abertura preservado sem alterar espaços nas extremidades. |
| `req.InitialMessage.Embeds.Title` | `string` | Não | Título do embed, limitado a 256 pontos de código Unicode. |
| `req.InitialMessage.Embeds.Description` | `string` | Não | Corpo textual do embed, com limite de 4096 pontos de código Unicode. |
| `req.InitialMessage.Embeds.URL` | `string` | Não | Endereço clicável associado ao título. |
| `req.InitialMessage.Embeds.Timestamp` | `string` | Não | Data e hora opcional em ISO-8601 mostrada no rodapé. |
| `req.InitialMessage.Embeds.Color` | `*int` | Não | Cor da barra lateral em RGB de 24 bits (de 0 até 0xFFFFFF). |
| `req.InitialMessage.Embeds.Footer.Text` | `string` | Sim | Texto do rodapé, com limite de 2048 pontos de código Unicode. |
| `req.InitialMessage.Embeds.Footer.IconURL` | `string` | Não | Endereço opcional de ícone exibido ao lado do texto do rodapé. |
| `req.InitialMessage.Embeds.Image.URL` | `string` | Sim | Endereço da mídia carregada pelo Discord. |
| `req.InitialMessage.Embeds.Thumbnail.URL` | `string` | Sim | Endereço da mídia carregada pelo Discord. |
| `req.InitialMessage.Embeds.Author.Name` | `string` | Sim | Nome de exibição do autor, limitado a 256 pontos de código Unicode. |
| `req.InitialMessage.Embeds.Author.URL` | `string` | Não | Link clicável opcional aplicado ao nome do autor. |
| `req.InitialMessage.Embeds.Author.IconURL` | `string` | Não | Endereço opcional da imagem de avatar do autor. |
| `req.InitialMessage.Embeds.Fields.Name` | `string` | Sim | Cabeçalho obrigatório do campo (até 256 pontos de código Unicode). |
| `req.InitialMessage.Embeds.Fields.Value` | `string` | Sim | Texto obrigatório do campo (até 1024 pontos de código Unicode). |
| `req.InitialMessage.Embeds.Fields.Inline` | `bool` | Não | Quando verdadeiro, exibe o campo lado a lado com outros campos compatíveis. |
| `req.InitialMessage.Mentions.AllowEveryone` | `bool` | Não | Libera notificações para menções @everyone e @here no conteúdo. |
| `req.InitialMessage.Mentions.AllowRoles` | `bool` | Não | Libera notificações para menções a cargos; sem lista específica, autoriza todos os cargos citados no texto. |
| `req.InitialMessage.Mentions.RoleIDs` | `[]string` | Não | Restringe as notificações de cargo a até 100 snowflakes informados; exige permissão de cargos ativada. |
| `req.InitialMessage.Mentions.AllowUsers` | `bool` | Não | Libera notificações para qualquer usuário mencionado no texto; é mutuamente exclusivo com a lista restrita de usuários. |
| `req.InitialMessage.Mentions.UserIDs` | `[]string` | Não | Restringe as notificações individuais a até 100 snowflakes de usuários, mantendo silenciosas as demais menções. |
| `req.InitialMessage.Mentions.RepliedUser` | `bool` | Não | Notifica o autor da mensagem respondida em BotClient.ReplyMessage, com padrão falso. |

**Retorno:** `(ThreadResult, error)`. Entrega os dados estruturados da thread aberta, incluindo identificador, canal pai, nome, tipo, identificador de registro e payload bruto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Snowflake do canal da thread criada. |
| `ParentID` | `string` | Snowflake do canal pai onde a thread foi aberta. |
| `Name` | `string` | Título atribuído à thread. |
| `Type` | `*int` | Código numérico do tipo de canal da thread, quando retornado pelo Discord. |
| `LogID` | `string` | Identificador do log de execução registrado pelo Composio. |
| `Raw` | `json.RawMessage` | Resposta JSON bruta devolvida pela ferramenta do Composio. |

**Erros para tratar:**

- `ErrMentionNotAllowed`: A mensagem inicial da thread inclui menção geral ou de cargo sem autorização explícita nas opções de menção.
- `ErrActionResultUncertain`: A criação terminou sem devolver o identificador da thread. Confira o canal no Discord antes de tentar abrir outro tópico.
- `ErrUnrecognizedResponse`: A resposta chegou em formato diferente do esperado pelo atalho. Consulte o payload bruto e o identificador de registro para verificar o resultado.
- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
slowmode := int64(10)
thread, err := botClient.OpenThread(ctx, discord.CreateThreadRequest{
	ChannelID:          "223456789012345678",
	Name:               "Acompanhamento do chamado 402",
	Type:               11,
	AutoArchiveMinutes: 1440,
	SlowmodeSeconds:    &slowmode,
})
if err != nil {
	return err
}
fmt.Println(thread.ID, thread.Name)
```

### BotClient.PinMessage

Fixa uma mensagem existente na área de avisos fixados de um canal do Discord, deixando o conteúdo em destaque para quem lê o canal. A escrita não é repetida automaticamente.

**Quando usar:** Logo após publicar um comunicado importante, ata de reunião ou guia de boas-vindas que precisa ficar fácil de achar no canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) PinMessage(ctx context.Context, in PinMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador do canal onde a mensagem está localizada. |
| `in.MessageID` | `string` | Sim | Identificador da mensagem que será fixada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o resultado da execução com o identificador de registro, o payload retornado e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A solicitação foi aceita, mas o corpo de retorno não pôde ser lido. Verifique a lista de mensagens fixadas no canal antes de repetir.
- `ErrProviderAPI`: O canal atingiu o limite de mensagens fixadas, a mensagem não existe mais ou o bot não tem permissão para gerenciar mensagens.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.PinMessage(ctx, discord.PinMessageParams{
	ChannelID: "223456789012345678",
	MessageID: "323456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.PreviewPruneGuild

Simula uma limpeza de membros inativos em um servidor e informa quantas contas seriam removidas conforme o número de dias e os cargos selecionados, sem expulsar ninguém.

**Quando usar:** Antes de executar uma limpeza real de membros inativos, para medir o impacto e validar o período de inatividade e os cargos incluídos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) PreviewPruneGuild(ctx context.Context, in PreviewPruneGuildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Days` | `*int64` | Não | Quantidade de dias de inatividade considerados na simulação, entre 1 e 30. |
| `in.GuildID` | `string` | Sim | Identificador do servidor em que a limpeza de inativos será simulada. |
| `in.IncludeRoles` | `[]string` | Não | Lista de identificadores de cargos que também entram na contagem de inativos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o JSON com a contagem estimada de membros elegíveis à remoção, o identificador de registro e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O bot não tem permissão para expulsar membros no servidor ou o número de dias informado está fora da faixa permitida.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
days := int64(30)
res, _, err := botClient.PreviewPruneGuild(ctx, discord.PreviewPruneGuildParams{
	GuildID:      "123456789012345678",
	Days:         &days,
	IncludeRoles: []string{"523456789012345678"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.PruneGuild

Remove definitivamente do servidor os membros inativos pelo intervalo de dias configurado, podendo incluir cargos específicos. A expulsão é irreversível, retira o acesso dessas pessoas ao servidor e não tem retentativa automática.

**Quando usar:** Após conferir a prévia de limpeza e aprovar a remoção em lote de contas inativas em servidores grandes.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) PruneGuild(ctx context.Context, in PruneGuildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Days` | `*int64` | Não | Número mínimo de dias de inatividade exigidos para remoção, entre 1 e 30, com padrão 7. |
| `in.GuildID` | `string` | Sim | Identificador do servidor onde os membros inativos serão removidos. |
| `in.IncludeRoles` | `[]string` | Não | Lista de identificadores de cargos incluídos na verificação de inatividade. |
| `in.ComputePruneCount` | `*bool` | Não | Quando verdadeiro (padrão), faz o Discord devolver a contagem exata de membros removidos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o JSON com o total de membros removidos quando o cálculo é solicitado, o identificador de registro e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A limpeza foi aceita pela plataforma, mas a resposta veio ilegível. Confira o log de auditoria do servidor antes de acionar outra limpeza.
- `ErrProviderAPI`: O bot não possui permissão para expulsar membros ou os parâmetros de dias e cargos foram rejeitados pelo servidor.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
days := int64(30)
computeCount := true
res, _, err := botClient.PruneGuild(ctx, discord.PruneGuildParams{
	GuildID:           "123456789012345678",
	Days:              &days,
	IncludeRoles:      []string{"523456789012345678"},
	ComputePruneCount: &computeCount,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.PurgeMessages

Apaga permanentemente entre 2 e 100 mensagens únicas com menos de 14 dias de um canal do Discord. Elimina identificadores repetidos antes de checar o mínimo, exige confirmação explícita e nunca repete a exclusão automaticamente.

**Quando usar:** Em rotinas de moderação para limpar spam, testes ou blocos recentes de conversa em um canal sem apagar mensagem por mensagem.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) PurgeMessages(ctx context.Context, req BulkDeleteMessagesRequest) (ActionResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.ChannelID` | `string` | Sim | Snowflake do canal alvo, obrigatório. |
| `req.MessageIDs` | `[]string` | Não | Lista com 2 a 100 snowflakes de mensagens publicadas há menos de 14 dias. |
| `req.Confirm` | `bool` | Não | Precisa ser verdadeiro para executar a remoção definitiva em lote. |

**Retorno:** `(ActionResult, error)`. Entrega o resultado da ação com o identificador de registro da execução e o payload bruto retornado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução gerado pelo Composio. |
| `Raw` | `json.RawMessage` | Corpo JSON original retornado pela chamada, sem alterações. |

**Erros para tratar:**

- `ErrConfirmationRequired`: A confirmação explícita de exclusão não foi marcada como verdadeira antes da chamada.
- `ErrProviderAPI`: O bot não tem permissão para gerenciar mensagens no canal ou o Discord recusou algum dos identificadores enviados.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
out, err := botClient.PurgeMessages(ctx, discord.BulkDeleteMessagesRequest{
	ChannelID: "223456789012345678",
	MessageIDs: []string{
		"1456789012345678901",
		"1456789012345678902",
	},
	Confirm: true,
})
if err != nil {
	return err
}
fmt.Println(out.LogID)
```

### BotClient.PutGuildsOnboarding

Substitui a configuração do fluxo de boas-vindas de um servidor do Discord, definindo se fica ativo, o modo de operação, as perguntas exibidas e os canais iniciais para novos membros. A alteração vale imediatamente e não tem repetição automática.

**Quando usar:** Ao provisionar ou atualizar a jornada de entrada de novos membros em um servidor comunitário de forma automatizada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) PutGuildsOnboarding(ctx context.Context, in PutGuildsOnboardingParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Mode` | `*int64` | Não | Modo de operação da integração, sendo 0 para padrão e 1 para avançado. |
| `in.Enabled` | `*bool` | Não | Indica se o fluxo de integração do servidor fica ativo. |
| `in.Prompts` | `[]json.RawMessage` | Não | Lista de até 5 perguntas de integração apresentadas aos novos membros em JSON bruto. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor cuja configuração de integração será atualizada. |
| `in.DefaultChannelIDs` | `[]string` | Não | Até 7 identificadores de canais em que novos membros entram ao concluir a integração. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o JSON com a configuração de boas-vindas aplicada, o identificador de registro e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A atualização foi aceita, mas o retorno não pôde ser interpretado. Consulte as configurações de boas-vindas no servidor antes de enviar novamente.
- `ErrProviderAPI`: O servidor não tem recursos de comunidade habilitados, o bot não pode gerenciar o servidor ou algum canal padrão informado é inválido.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
mode := int64(0)
enabled := true
res, _, err := botClient.PutGuildsOnboarding(ctx, discord.PutGuildsOnboardingParams{
	GuildID:           "123456789012345678",
	Mode:              &mode,
	Enabled:           &enabled,
	DefaultChannelIDs: []string{"223456789012345678", "223456789012345679"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.ReadChannelHistory

Percorre automaticamente várias páginas de mensagens de um canal ou thread e devolve o histórico ordenado da mensagem mais antiga para a mais recente. Sem a permissão de histórico ou acesso ao conteúdo de mensagens, o texto pode vir vazio.

**Quando usar:** Para exportar uma conversa inteira, resumir discussões de uma thread ou coletar mensagens em ordem cronológica sem gerenciar cursores manualmente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ReadChannelHistory(ctx context.Context, req ChannelHistoryRequest) (ChannelHistoryResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.ChannelID` | `string` | Sim | Snowflake do canal ou thread de origem, obrigatório. |
| `req.Before` | `string` | Não | Busca mensagens mais antigas que este snowflake; não pode ser combinado com After ou Around. |
| `req.After` | `string` | Não | Busca mensagens mais novas que este snowflake; não pode ser combinado com Before ou Around. |
| `req.Around` | `string` | Não | Busca uma única página ao redor deste snowflake; exige MaxPages igual a 0 ou 1 e exclui Before e After. |
| `req.PageSize` | `int` | Não | Quantidade de mensagens por página, de 1 a 100, com padrão 50. |
| `req.MaxPages` | `int` | Não | Limite máximo de chamadas paginadas à API; padrão 10 e mínimo zero. |
| `req.MaxMessages` | `int` | Não | Teto de mensagens devolvidas no total; zero remove o limite. |

**Retorno:** `(ChannelHistoryResult, error)`. Entrega o histórico consolidado em ordem cronológica crescente, os limites de início e fim, a contagem de páginas lidas, o aviso de corte e os registros de cada página.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ChannelID` | `string` | Snowflake do canal consultado. |
| `Messages` | `[]Message` | Mensagens retornadas, ordenadas da mais antiga para a mais nova pelo valor inteiro do snowflake. |
| `OldestID` | `string` | Snowflake da mensagem mais antiga presente na lista, quando houver. |
| `NewestID` | `string` | Snowflake da mensagem mais recente presente na lista, quando houver. |
| `PagesRead` | `int` | Total de páginas efetivamente lidas durante a chamada. |
| `Truncated` | `bool` | Indica se ainda podem existir mais páginas ou se MaxMessages interrompeu a coleta. |
| `LogIDs` | `[]string` | Identificadores de log do Composio referentes a cada página buscada. |
| `Raws` | `[]json.RawMessage` | Payloads JSON originais de cada página recebida. |

**Erros para tratar:**

- `ErrRepeatedCursor`: O Discord repetiu um cursor de paginação já solicitado nesta mesma leitura. O histórico parcial obtido até o ponto da falha acompanha o erro.
- `ErrUnrecognizedResponse`: Uma das páginas voltou em estrutura inesperada ou com identificador de mensagem inválido.
- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
history, err := botClient.ReadChannelHistory(ctx, discord.ChannelHistoryRequest{
	ChannelID:   "223456789012345678",
	PageSize:    50,
	MaxPages:    3,
	MaxMessages: 120,
})
if err != nil {
	return err
}
fmt.Println(len(history.Messages), history.PagesRead, history.Truncated)
```

### BotClient.RemoveChannel

Apaga permanentemente um canal do Discord junto com todo o seu histórico de mensagens e permissões, sem chance de restauração. Exige confirmação explícita e nunca repete a chamada automaticamente.

**Quando usar:** Ao encerrar um canal temporário de projeto, evento ou atendimento depois de confirmar que o histórico não será mais necessário.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) RemoveChannel(ctx context.Context, req DeleteChannelRequest) (ActionResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.ChannelID` | `string` | Sim | Snowflake do canal a excluir de forma definitiva, obrigatório. |
| `req.Confirm` | `bool` | Não | Precisa ser verdadeiro para liberar a exclusão irreversível. |

**Retorno:** `(ActionResult, error)`. Entrega o resultado da exclusão com o identificador de registro da execução e o payload bruto retornado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução gerado pelo Composio. |
| `Raw` | `json.RawMessage` | Corpo JSON original retornado pela chamada, sem alterações. |

**Erros para tratar:**

- `ErrConfirmationRequired`: A confirmação explícita de exclusão não foi ativada na requisição.
- `ErrProviderAPI`: O canal já foi removido ou o bot não tem permissão para gerenciar canais no servidor.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
out, err := botClient.RemoveChannel(ctx, discord.DeleteChannelRequest{
	ChannelID: "223456789012345678",
	Confirm:   true,
})
if err != nil {
	return err
}
fmt.Println(out.LogID)
```

### BotClient.RemoveGuild

Exclui permanentemente um servidor inteiro do Discord, destruindo canais, cargos, mensagens e vínculos de membros sem possibilidade de recuperação. Exige confirmação explícita, repetição exata do identificador do servidor e nunca faz retentativa automática.

**Quando usar:** Apenas para desativar de vez um servidor de testes ou ambiente descartável cujo proprietário seja a própria aplicação do bot.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) RemoveGuild(ctx context.Context, req DeleteGuildRequest) (ActionResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.GuildID` | `string` | Sim | Snowflake do servidor que será apagado, obrigatório. |
| `req.ConfirmGuildID` | `string` | Não | Deve repetir exatamente o valor de GuildID para evitar exclusões acidentais. |
| `req.Confirm` | `bool` | Não | Precisa ser verdadeiro para confirmar a exclusão definitiva do servidor. |

**Retorno:** `(ActionResult, error)`. Entrega o resultado da exclusão com o identificador de registro da execução e o payload bruto retornado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador do registro de execução gerado pelo Composio. |
| `Raw` | `json.RawMessage` | Corpo JSON original retornado pela chamada, sem alterações. |

**Erros para tratar:**

- `ErrConfirmationRequired`: A confirmação explícita não foi marcada ou o identificador repetido para confirmação não coincide com o identificador do servidor.
- `ErrProviderAPI`: O bot não é o proprietário do servidor ou o servidor não foi encontrado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
out, err := botClient.RemoveGuild(ctx, discord.DeleteGuildRequest{
	GuildID:        "123456789012345678",
	ConfirmGuildID: "123456789012345678",
	Confirm:        true,
})
if err != nil {
	return err
}
fmt.Println(out.LogID)
```

### BotClient.ReorderGuildRoles

Altera a posição hierárquica dos cargos dentro de um servidor do Discord, com opção de gravar o motivo no log de auditoria. A nova hierarquia entra em vigor imediatamente e a escrita não sofre repetição automática.

**Quando usar:** Ao reorganizar níveis de moderação ou ajustar a prioridade visual e de permissões dos cargos de um servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ReorderGuildRoles(ctx context.Context, in ReorderGuildRolesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor cujos cargos serão reordenados. |
| `in.RolePositions` | `[]json.RawMessage` | Sim | Lista de objetos JSON com os cargos e suas novas posições na hierarquia. |
| `in.AuditLogReason` | `string` | Não | Motivo opcional registrado no log de auditoria do servidor, com 1 a 512 caracteres. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o JSON com a lista atualizada de cargos do servidor, o identificador de registro e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: O pedido foi aceito pelo servidor, mas o retorno não pôde ser lido. Confira a ordem atual dos cargos no Discord antes de reenviar.
- `ErrProviderAPI`: O bot não tem permissão para gerenciar cargos ou tentou mover um cargo acima da própria posição na hierarquia.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.ReorderGuildRoles(ctx, discord.ReorderGuildRolesParams{
	GuildID: "123456789012345678",
	RolePositions: []json.RawMessage{
		json.RawMessage(`{"id":"523456789012345678","position":2}`),
	},
	AuditLogReason: "Ajuste de hierarquia da equipe de suporte",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.ReplyMessage

Publica uma resposta vinculada a uma mensagem específica em um canal do Discord como o bot, ficando visível a todos que podem ler o canal. Por padrão não notifica o autor da mensagem original nem dispara menções gerais ou de cargo, e nunca repete o envio automaticamente.

**Quando usar:** Para responder a uma dúvida, comando ou relato mantendo a referência visual direta à mensagem original no canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) ReplyMessage(ctx context.Context, req ReplyMessageRequest) (MessageResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.ChannelID` | `string` | Sim | Snowflake obrigatório do canal que contém a mensagem original. |
| `req.MessageID` | `string` | Sim | Snowflake obrigatório da mensagem que será respondida. |
| `req.Content` | `string` | Não | Texto da resposta preservado exatamente como informado, com até 2000 caracteres Unicode; obrigatório quando não há embeds. |
| `req.Embeds.Title` | `string` | Não | Título do embed, limitado a 256 pontos de código Unicode. |
| `req.Embeds.Description` | `string` | Não | Corpo textual do embed, com limite de 4096 pontos de código Unicode. |
| `req.Embeds.URL` | `string` | Não | Endereço clicável associado ao título. |
| `req.Embeds.Timestamp` | `string` | Não | Data e hora opcional em ISO-8601 mostrada no rodapé. |
| `req.Embeds.Color` | `*int` | Não | Cor da barra lateral em RGB de 24 bits (de 0 até 0xFFFFFF). |
| `req.Embeds.Footer.Text` | `string` | Sim | Texto do rodapé, com limite de 2048 pontos de código Unicode. |
| `req.Embeds.Footer.IconURL` | `string` | Não | Endereço opcional de ícone exibido ao lado do texto do rodapé. |
| `req.Embeds.Image.URL` | `string` | Sim | Endereço da mídia carregada pelo Discord. |
| `req.Embeds.Thumbnail.URL` | `string` | Sim | Endereço da mídia carregada pelo Discord. |
| `req.Embeds.Author.Name` | `string` | Sim | Nome de exibição do autor, limitado a 256 pontos de código Unicode. |
| `req.Embeds.Author.URL` | `string` | Não | Link clicável opcional aplicado ao nome do autor. |
| `req.Embeds.Author.IconURL` | `string` | Não | Endereço opcional da imagem de avatar do autor. |
| `req.Embeds.Fields.Name` | `string` | Sim | Cabeçalho obrigatório do campo (até 256 pontos de código Unicode). |
| `req.Embeds.Fields.Value` | `string` | Sim | Texto obrigatório do campo (até 1024 pontos de código Unicode). |
| `req.Embeds.Fields.Inline` | `bool` | Não | Quando verdadeiro, exibe o campo lado a lado com outros campos compatíveis. |
| `req.FailIfNotExists` | `*bool` | Não | Controla se o Discord deve falhar caso a mensagem original não exista; o padrão da API é verdadeiro. |
| `req.PingRepliedUser` | `bool` | Não | Notifica o autor da mensagem original quando verdadeiro, ficando desligado por padrão. |
| `req.TTS` | `bool` | Não | Envia a resposta com leitura de texto em voz alta quando verdadeiro. |
| `req.SuppressEmbeds` | `bool` | Não | Ativa a flag que oculta pré-visualizações de links na resposta. |
| `req.SuppressNotifications` | `bool` | Não | Ativa a flag que envia a resposta sem disparar notificação push ou sonora. |
| `req.Mentions.AllowEveryone` | `bool` | Não | Libera notificações para menções @everyone e @here no conteúdo. |
| `req.Mentions.AllowRoles` | `bool` | Não | Libera notificações para menções a cargos; sem lista específica, autoriza todos os cargos citados no texto. |
| `req.Mentions.RoleIDs` | `[]string` | Não | Restringe as notificações de cargo a até 100 snowflakes informados; exige permissão de cargos ativada. |
| `req.Mentions.AllowUsers` | `bool` | Não | Libera notificações para qualquer usuário mencionado no texto; é mutuamente exclusivo com a lista restrita de usuários. |
| `req.Mentions.UserIDs` | `[]string` | Não | Restringe as notificações individuais a até 100 snowflakes de usuários, mantendo silenciosas as demais menções. |
| `req.Mentions.RepliedUser` | `bool` | Não | Notifica o autor da mensagem respondida em BotClient.ReplyMessage, com padrão falso. |

**Retorno:** `(MessageResult, error)`. Entrega os dados da resposta publicada, com identificador da mensagem, canal, servidor, carimbo de data, identificador de registro e payload bruto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Snowflake da mensagem recém-criada. |
| `ChannelID` | `string` | Snowflake do canal de destino onde a mensagem foi gravada. |
| `GuildID` | `string` | Snowflake do servidor, quando retornado pelo Discord. |
| `Timestamp` | `string` | Carimbo ISO 8601 de criação da mensagem, quando fornecido na resposta. |
| `LogID` | `string` | Identificador do log de execução gerado pelo Composio. |
| `Raw` | `json.RawMessage` | Resposta JSON original devolvida pela ferramenta sem modificações. |

**Erros para tratar:**

- `ErrMentionNotAllowed`: O texto da resposta tenta mencionar todos os membros ou um cargo sem liberação explícita na política de menções.
- `ErrMessageResultUncertain`: O envio concluiu sem devolver o identificador da nova mensagem. Confira o canal no Discord antes de enviar outra resposta.
- `ErrUnrecognizedResponse`: A resposta voltou em formato inesperado para o atalho. Inspecione o payload bruto e o identificador de registro.
- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
msg, err := botClient.ReplyMessage(ctx, discord.ReplyMessageRequest{
	ChannelID:       "223456789012345678",
	MessageID:       "323456789012345678",
	Content:         "Chamado registrado na fila de atendimento.",
	PingRepliedUser: true,
})
if err != nil {
	return err
}
fmt.Println(msg.ID, msg.ChannelID)
```

### BotClient.SearchGuildMembers

Procura membros de um servidor cujo nome de usuário ou apelido comece com o texto informado, respeitando o limite de resultados escolhido.

**Quando usar:** Para localizar o identificador de um participante pelo nome ou apelido antes de atribuir um cargo, mencionar ou consultar o perfil dele.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) SearchGuildMembers(ctx context.Context, in SearchGuildMembersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de membros retornados, entre 1 e 1000. |
| `in.Query` | `string` | Sim | Termo procurado nos nomes de usuário ou apelidos dos membros. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor onde a busca será executada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o JSON com os membros compatíveis encontrados, o identificador de registro da chamada e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O servidor não foi encontrado ou o bot não tem acesso para consultar a lista de membros.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
limit := int64(10)
res, _, err := botClient.SearchGuildMembers(ctx, discord.SearchGuildMembersParams{
	GuildID: "123456789012345678",
	Query:   "marina",
	Limit:   &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.SearchGuildMessages

Pesquisa mensagens em um servidor do Discord filtrando por texto, autores, canais, faixa de identificadores e ordem de classificação.

**Quando usar:** Para encontrar ocorrências de um assunto espalhadas por vários canais do servidor sem precisar percorrer o histórico de cada canal separadamente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) SearchGuildMessages(ctx context.Context, in SearchGuildMessagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de grupos de resultado devolvidos, de 1 a 25. |
| `in.MaxID` | `string` | Não | Snowflake limite da mensagem mais recente considerada na busca. |
| `in.MinID` | `string` | Não | Snowflake limite da mensagem mais antiga considerada na busca. |
| `in.Offset` | `*int64` | Não | Deslocamento inicial da paginação de resultados, de 0 a 9975. |
| `in.Content` | `string` | Não | Texto buscado no corpo das mensagens, com limite de 1024 caracteres. |
| `in.SortBy` | `string` | Não | Forma de ordenação dos resultados, por relevância ou data da mensagem. |
| `in.GuildID` | `string` | Sim | Snowflake do servidor alvo da pesquisa. |
| `in.AuthorID` | `[]string` | Não | Lista de 1 a 100 snowflakes de autores para restringir a pesquisa. |
| `in.ChannelID` | `[]string` | Não | Lista de 1 a 500 snowflakes de canais onde procurar as mensagens. |
| `in.SortOrder` | `string` | Não | Direção da ordenação, em ordem crescente ou decrescente. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Entrega o JSON com os grupos de mensagens encontrados pela busca, o identificador de registro da execução e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O servidor não está disponível para busca, o bot não tem acesso aos canais filtrados ou o deslocamento informado passou do limite.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
limit := int64(10)
res, _, err := botClient.SearchGuildMessages(ctx, discord.SearchGuildMessagesParams{
	GuildID:   "123456789012345678",
	Content:   "deploy",
	ChannelID: []string{"223456789012345678"},
	SortBy:    "timestamp",
	SortOrder: "desc",
	Limit:     &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, len(res.Data))
```

### BotClient.SendDirectMessage

Abre ou recupera o canal privado individual com um usuário e envia uma mensagem direta visível apenas para o bot e o destinatário. Exige uma aplicação própria do Discord conectada, pois mensagens diretas não funcionam no bot gerenciado pelo Composio.

**Quando usar:** Para enviar confirmações privadas, links pessoais ou avisos individuais que não devem aparecer em canais públicos do servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) SendDirectMessage(ctx context.Context, req DirectMessageRequest) (DirectMessageResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.RecipientID` | `string` | Sim | Snowflake do usuário destinatário da mensagem direta. |
| `req.Content` | `string` | Não | Texto da mensagem direta preservado sem remover espaços nas pontas (até 2000 pontos de código Unicode); obrigatório quando não houver embeds. |
| `req.Embeds.Title` | `string` | Não | Título do embed, limitado a 256 pontos de código Unicode. |
| `req.Embeds.Description` | `string` | Não | Corpo textual do embed, com limite de 4096 pontos de código Unicode. |
| `req.Embeds.URL` | `string` | Não | Endereço clicável associado ao título. |
| `req.Embeds.Timestamp` | `string` | Não | Data e hora opcional em ISO-8601 mostrada no rodapé. |
| `req.Embeds.Color` | `*int` | Não | Cor da barra lateral em RGB de 24 bits (de 0 até 0xFFFFFF). |
| `req.Embeds.Footer.Text` | `string` | Sim | Texto do rodapé, com limite de 2048 pontos de código Unicode. |
| `req.Embeds.Footer.IconURL` | `string` | Não | Endereço opcional de ícone exibido ao lado do texto do rodapé. |
| `req.Embeds.Image.URL` | `string` | Sim | Endereço da mídia carregada pelo Discord. |
| `req.Embeds.Thumbnail.URL` | `string` | Sim | Endereço da mídia carregada pelo Discord. |
| `req.Embeds.Author.Name` | `string` | Sim | Nome de exibição do autor, limitado a 256 pontos de código Unicode. |
| `req.Embeds.Author.URL` | `string` | Não | Link clicável opcional aplicado ao nome do autor. |
| `req.Embeds.Author.IconURL` | `string` | Não | Endereço opcional da imagem de avatar do autor. |
| `req.Embeds.Fields.Name` | `string` | Sim | Cabeçalho obrigatório do campo (até 256 pontos de código Unicode). |
| `req.Embeds.Fields.Value` | `string` | Sim | Texto obrigatório do campo (até 1024 pontos de código Unicode). |
| `req.Embeds.Fields.Inline` | `bool` | Não | Quando verdadeiro, exibe o campo lado a lado com outros campos compatíveis. |
| `req.Mentions.AllowEveryone` | `bool` | Não | Libera notificações para menções @everyone e @here no conteúdo. |
| `req.Mentions.AllowRoles` | `bool` | Não | Libera notificações para menções a cargos; sem lista específica, autoriza todos os cargos citados no texto. |
| `req.Mentions.RoleIDs` | `[]string` | Não | Restringe as notificações de cargo a até 100 snowflakes informados; exige permissão de cargos ativada. |
| `req.Mentions.AllowUsers` | `bool` | Não | Libera notificações para qualquer usuário mencionado no texto; é mutuamente exclusivo com a lista restrita de usuários. |
| `req.Mentions.UserIDs` | `[]string` | Não | Restringe as notificações individuais a até 100 snowflakes de usuários, mantendo silenciosas as demais menções. |
| `req.Mentions.RepliedUser` | `bool` | Não | Notifica o autor da mensagem respondida em BotClient.ReplyMessage, com padrão falso. |

**Retorno:** `(DirectMessageResult, error)`. Entrega o identificador do canal privado aberto, o identificador e a data da mensagem enviada, além da sequência de registros e payloads das duas etapas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DMChannelID` | `string` | Snowflake do canal privado 1-para-1 aberto para a conversa. |
| `MessageID` | `string` | Snowflake da mensagem enviada no canal privado. |
| `Timestamp` | `string` | Data e hora da mensagem no formato ISO-8601, quando informada. |
| `LogIDs` | `[]string` | Identificadores de log do Composio na ordem das chamadas executadas. |
| `Raws` | `[]json.RawMessage` | Respostas JSON brutas devolvidas em cada etapa, na ordem de execução. |

**Erros para tratar:**

- `ErrMentionNotAllowed`: O conteúdo inclui menção geral ou de cargo sem permissão explícita na política de menções.
- `ErrActionResultUncertain`: A abertura da conversa privada concluiu sem informar o identificador do canal. Confira antes de tentar enviar novamente.
- `ErrMessageResultUncertain`: O envio da mensagem terminou sem devolver o identificador. Verifique a conversa antes de reenviar para evitar duplicidade.
- `ErrProviderAPI`: O destinatário bloqueou mensagens diretas de membros do servidor, o usuário não compartilha servidor com o bot ou a conta conectada usa o bot gerenciado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
dm, err := botClient.SendDirectMessage(ctx, discord.DirectMessageRequest{
	RecipientID: "623456789012345678",
	Content:     "Seu acesso ao ambiente de homologação foi liberado.",
})
if err != nil {
	return err
}
fmt.Println(dm.DMChannelID, dm.MessageID)
```

### BotClient.SendMessage

Publica uma mensagem de texto e cartões ricos como bot em um canal ou tópico do Discord. O conteúdo fica visível imediatamente para todos os membros com permissão de leitura naquele canal, com menções silenciadas por padrão para evitar notificações acidentais.

**Quando usar:** Para disparar avisos operacionais, respostas de atendimento ou resumos formatados em um canal do servidor com validação prévia de limites de texto e cartões.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) SendMessage(ctx context.Context, req SendMessageRequest) (MessageResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.ChannelID` | `string` | Sim | Snowflake obrigatório do canal ou da thread de destino. |
| `req.Content` | `string` | Não | Texto da mensagem mantido exatamente como recebido, até 2000 caracteres Unicode; obrigatório se não houver embeds. |
| `req.Embeds.Title` | `string` | Não | Título do embed, limitado a 256 pontos de código Unicode. |
| `req.Embeds.Description` | `string` | Não | Corpo textual do embed, com limite de 4096 pontos de código Unicode. |
| `req.Embeds.URL` | `string` | Não | Endereço clicável associado ao título. |
| `req.Embeds.Timestamp` | `string` | Não | Data e hora opcional em ISO-8601 mostrada no rodapé. |
| `req.Embeds.Color` | `*int` | Não | Cor da barra lateral em RGB de 24 bits (de 0 até 0xFFFFFF). |
| `req.Embeds.Footer.Text` | `string` | Sim | Texto do rodapé, com limite de 2048 pontos de código Unicode. |
| `req.Embeds.Footer.IconURL` | `string` | Não | Endereço opcional de ícone exibido ao lado do texto do rodapé. |
| `req.Embeds.Image.URL` | `string` | Sim | Endereço da mídia carregada pelo Discord. |
| `req.Embeds.Thumbnail.URL` | `string` | Sim | Endereço da mídia carregada pelo Discord. |
| `req.Embeds.Author.Name` | `string` | Sim | Nome de exibição do autor, limitado a 256 pontos de código Unicode. |
| `req.Embeds.Author.URL` | `string` | Não | Link clicável opcional aplicado ao nome do autor. |
| `req.Embeds.Author.IconURL` | `string` | Não | Endereço opcional da imagem de avatar do autor. |
| `req.Embeds.Fields.Name` | `string` | Sim | Cabeçalho obrigatório do campo (até 256 pontos de código Unicode). |
| `req.Embeds.Fields.Value` | `string` | Sim | Texto obrigatório do campo (até 1024 pontos de código Unicode). |
| `req.Embeds.Fields.Inline` | `bool` | Não | Quando verdadeiro, exibe o campo lado a lado com outros campos compatíveis. |
| `req.TTS` | `bool` | Não | Quando verdadeiro, solicita reprodução da mensagem por síntese de voz. |
| `req.SuppressEmbeds` | `bool` | Não | Quando verdadeiro, marca a mensagem para não exibir pré-visualizações automáticas. |
| `req.SuppressNotifications` | `bool` | Não | Quando verdadeiro, publica a mensagem de forma silenciosa, sem notificação. |
| `req.Mentions.AllowEveryone` | `bool` | Não | Libera notificações para menções @everyone e @here no conteúdo. |
| `req.Mentions.AllowRoles` | `bool` | Não | Libera notificações para menções a cargos; sem lista específica, autoriza todos os cargos citados no texto. |
| `req.Mentions.RoleIDs` | `[]string` | Não | Restringe as notificações de cargo a até 100 snowflakes informados; exige permissão de cargos ativada. |
| `req.Mentions.AllowUsers` | `bool` | Não | Libera notificações para qualquer usuário mencionado no texto; é mutuamente exclusivo com a lista restrita de usuários. |
| `req.Mentions.UserIDs` | `[]string` | Não | Restringe as notificações individuais a até 100 snowflakes de usuários, mantendo silenciosas as demais menções. |
| `req.Mentions.RepliedUser` | `bool` | Não | Notifica o autor da mensagem respondida em BotClient.ReplyMessage, com padrão falso. |

**Retorno:** `(MessageResult, error)`. Devolve os dados da mensagem publicada, incluindo o identificador gerado, o canal de destino, o carimbo de data e hora, o identificador de registro no Composio e o corpo bruto da resposta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Snowflake da mensagem recém-criada. |
| `ChannelID` | `string` | Snowflake do canal de destino onde a mensagem foi gravada. |
| `GuildID` | `string` | Snowflake do servidor, quando retornado pelo Discord. |
| `Timestamp` | `string` | Carimbo ISO 8601 de criação da mensagem, quando fornecido na resposta. |
| `LogID` | `string` | Identificador do log de execução gerado pelo Composio. |
| `Raw` | `json.RawMessage` | Resposta JSON original devolvida pela ferramenta sem modificações. |

**Erros para tratar:**

- `ErrMentionNotAllowed`: O texto contém menção geral ou menção a cargo sem autorização explícita nas opções de menção. Remova a marcação ou habilite a permissão correspondente antes de enviar.
- `ErrMessageResultUncertain`: O envio foi aceito sem devolver o identificador da mensagem criada. Confira o canal no Discord antes de reenviar para não duplicar o aviso.
- `ErrUnrecognizedResponse`: A ferramenta respondeu sucesso em um formato inesperado para o atalho. Consulte o corpo bruto e o registro da execução para conferir o retorno.
- `ErrProviderAPI`: O Discord recusou o envio, geralmente por falta de permissão de escrita no canal, canal inexistente ou tópico arquivado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
color := 0x2563EB
msg, err := botClient.SendMessage(ctx, discord.SendMessageRequest{
	ChannelID: "1234567890123456789",
	Content:   "Publicação concluída no ambiente de produção.",
	Embeds: []discord.Embed{
		{
			Title:       "Resumo da entrega",
			Description: "Todos os serviços responderam normalmente após a atualização.",
			Color:       &color,
		},
	},
})
if err != nil {
	return err
}
fmt.Println(msg.ID, msg.ChannelID)
```

### BotClient.SendWebhook

Envia uma mensagem, cartões ricos ou enquete por meio de um webhook oficial do Discord. A publicação aparece no canal vinculado ao webhook (ou no tópico informado) para todos os membros com acesso de leitura, podendo usar nome e avatar personalizados e protegendo o segredo do webhook contra vazamento em registros.

**Quando usar:** Ao publicar alertas de monitoramento, integrações externas ou comunicados com identidade visual própria sem expor o token do webhook nos registros da aplicação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) SendWebhook(ctx context.Context, req SendWebhookRequest) (WebhookMessageResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.WebhookID` | `string` | Não | Snowflake do webhook usado em conjunto com o token secreto; não pode ser usado com a URL completa. |
| `req.WebhookToken` | `Secret` | Não | Token secreto do webhook protegido pelo tipo Secret; exclusivo em relação à URL completa. |
| `req.WebhookURL` | `Secret` | Não | URL oficial completa do webhook do Discord protegida pelo tipo Secret; não pode ser combinada com identificador e token separados. |
| `req.Content` | `string` | Não | Texto enviado pelo webhook sem remoção de espaços, com limite de 2000 caracteres Unicode. |
| `req.Embeds.Title` | `string` | Não | Título do embed, limitado a 256 pontos de código Unicode. |
| `req.Embeds.Description` | `string` | Não | Corpo textual do embed, com limite de 4096 pontos de código Unicode. |
| `req.Embeds.URL` | `string` | Não | Endereço clicável associado ao título. |
| `req.Embeds.Timestamp` | `string` | Não | Data e hora opcional em ISO-8601 mostrada no rodapé. |
| `req.Embeds.Color` | `*int` | Não | Cor da barra lateral em RGB de 24 bits (de 0 até 0xFFFFFF). |
| `req.Embeds.Footer.Text` | `string` | Sim | Texto do rodapé, com limite de 2048 pontos de código Unicode. |
| `req.Embeds.Footer.IconURL` | `string` | Não | Endereço opcional de ícone exibido ao lado do texto do rodapé. |
| `req.Embeds.Image.URL` | `string` | Sim | Endereço da mídia carregada pelo Discord. |
| `req.Embeds.Thumbnail.URL` | `string` | Sim | Endereço da mídia carregada pelo Discord. |
| `req.Embeds.Author.Name` | `string` | Sim | Nome de exibição do autor, limitado a 256 pontos de código Unicode. |
| `req.Embeds.Author.URL` | `string` | Não | Link clicável opcional aplicado ao nome do autor. |
| `req.Embeds.Author.IconURL` | `string` | Não | Endereço opcional da imagem de avatar do autor. |
| `req.Embeds.Fields.Name` | `string` | Sim | Cabeçalho obrigatório do campo (até 256 pontos de código Unicode). |
| `req.Embeds.Fields.Value` | `string` | Sim | Texto obrigatório do campo (até 1024 pontos de código Unicode). |
| `req.Embeds.Fields.Inline` | `bool` | Não | Quando verdadeiro, exibe o campo lado a lado com outros campos compatíveis. |
| `req.Poll` | `json.RawMessage` | Não | Objeto JSON opcional com a definição de uma enquete do Discord. |
| `req.Username` | `string` | Não | Nome de exibição temporário do webhook nesta mensagem, até 80 caracteres Unicode. |
| `req.AvatarURL` | `string` | Não | Endereço HTTPS usado para substituir a imagem de perfil do webhook nesta mensagem. |
| `req.ThreadID` | `string` | Não | Snowflake de uma thread existente para postar nela; não pode ser usado junto com nome de nova thread. |
| `req.ThreadName` | `string` | Não | Nome de até 100 caracteres Unicode para abrir uma nova thread em canal de fórum; exclusivo em relação à thread existente. |
| `req.AppliedTags` | `[]string` | Não | Lista de snowflakes de tags de fórum aplicadas ao criar uma nova thread. |
| `req.Wait` | `*bool` | Não | Define se a execução aguarda o retorno da mensagem criada; o padrão é verdadeiro, exigindo ponteiro falso para desligar. |
| `req.TTS` | `bool` | Não | Quando verdadeiro, ativa a leitura de texto em voz alta para a mensagem. |
| `req.SuppressEmbeds` | `bool` | Não | Quando verdadeiro, impede a exibição de pré-visualizações de links na mensagem. |
| `req.SuppressNotifications` | `bool` | Não | Quando verdadeiro, envia a publicação sem disparar alertas sonoros ou push. |
| `req.Mentions.AllowEveryone` | `bool` | Não | Libera notificações para menções @everyone e @here no conteúdo. |
| `req.Mentions.AllowRoles` | `bool` | Não | Libera notificações para menções a cargos; sem lista específica, autoriza todos os cargos citados no texto. |
| `req.Mentions.RoleIDs` | `[]string` | Não | Restringe as notificações de cargo a até 100 snowflakes informados; exige permissão de cargos ativada. |
| `req.Mentions.AllowUsers` | `bool` | Não | Libera notificações para qualquer usuário mencionado no texto; é mutuamente exclusivo com a lista restrita de usuários. |
| `req.Mentions.UserIDs` | `[]string` | Não | Restringe as notificações individuais a até 100 snowflakes de usuários, mantendo silenciosas as demais menções. |
| `req.Mentions.RepliedUser` | `bool` | Não | Notifica o autor da mensagem respondida em BotClient.ReplyMessage, com padrão falso. |

**Retorno:** `(WebhookMessageResult, error)`. Devolve o identificador da mensagem criada (quando a confirmação de entrega está ativa), o canal de destino, o registro de execução no Composio e o retorno bruto já mascarado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MessageID` | `string` | Identificador snowflake da mensagem criada; fica vazio quando Wait é falso. |
| `ChannelID` | `string` | Identificador snowflake do canal de destino quando informado na resposta. |
| `LogID` | `string` | Identificador do registro de execução gerado pelo Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto retornado pelo Discord, nunca impresso por String ou GoString. |

**Erros para tratar:**

- `ErrMentionNotAllowed`: A mensagem inclui marcação de todos ou de cargos sem liberação explícita na política de menções.
- `ErrMessageResultUncertain`: A execução do webhook concluiu sem informar o identificador da mensagem. Verifique o canal de destino no Discord antes de repetir o disparo.
- `ErrUnrecognizedResponse`: A resposta do webhook veio em formato diferente do esperado pelo atalho. Leia o retorno bruto mascarado para diagnosticar.
- `ErrProviderAPI`: O Discord rejeitou o webhook, por exemplo quando ele foi removido do canal ou o token não confere.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, err := botClient.SendWebhook(ctx, discord.SendWebhookRequest{
	WebhookURL: discord.NewSecret("https://discord.com/api/webhooks/1234567890123456789/token-ficticio-exemplo"),
	Username:   "Monitor de Serviços",
	Content:    "Verificação diária concluída sem falhas.",
})
if err != nil {
	return err
}
fmt.Println(res.MessageID, res.ChannelID)
```

### BotClient.SetChannelPermissionOverwrite

Define ou substitui as regras específicas de permissão de um cargo ou de um membro em um canal do servidor. A alteração entra em vigor imediatamente e pode liberar ou bloquear leitura, envio de mensagens e outras ações apenas naquele canal.

**Quando usar:** Ao abrir um canal privado para um grupo selecionado, restringir quem pode publicar em um canal de avisos ou conceder acesso temporário a um membro específico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) SetChannelPermissionOverwrite(ctx context.Context, in SetChannelPermissionOverwriteParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Deny` | `string` | Não | Máscara de bits em formato texto com as permissões negadas. |
| `in.Type` | `int64` | Sim | Tipo do alvo da permissão: 0 para cargo ou 1 para membro. |
| `in.Allow` | `string` | Não | Máscara de bits em formato texto com as permissões concedidas. |
| `in.ChannelID` | `string` | Sim | Identificador do canal onde a regra de permissão será gravada. |
| `in.OverwriteID` | `string` | Sim | Identificador do cargo ou do usuário afetado pela regra. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado bruto da execução no Composio e os metadados HTTP da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord bloqueou a mudança porque o bot não tem permissão para gerenciar cargos no canal ou tentou conceder permissões que o próprio bot não possui.
- `composio.ErrWriteResponseUnreadable`: A alteração de permissão foi aceita, mas o corpo de resposta não pôde ser lido. Inspecione as permissões do canal no Discord antes de aplicar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.SetChannelPermissionOverwrite(ctx, discord.SetChannelPermissionOverwriteParams{
	ChannelID:   "1234567890123456789",
	OverwriteID: "9876543210987654321",
	Type:        0,
	Allow:       "1024",
	Deny:        "2048",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.SyncGuildTemplate

Atualiza um modelo salvo do servidor para refletir a estrutura atual de canais, categorias e cargos. Quem criar novos servidores a partir desse modelo passará a receber a versão sincronizada.

**Quando usar:** Depois de reorganizar canais, ajustar permissões padrão ou criar novos cargos em um servidor de referência que serve de base para outros servidores.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) SyncGuildTemplate(ctx context.Context, in SyncGuildTemplateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador do servidor de origem do modelo. |
| `in.TemplateCode` | `string` | Sim | Código único do modelo de servidor que será atualizado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados atualizados do modelo do servidor encapsulados no resultado da ferramenta e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O servidor ou o código do modelo não foi encontrado, ou o bot não tem permissão para gerenciar o servidor.
- `composio.ErrWriteResponseUnreadable`: A sincronização retornou sucesso sem corpo legível. Confira o estado do modelo no servidor antes de repetir a operação.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.SyncGuildTemplate(ctx, discord.SyncGuildTemplateParams{
	GuildID:      "1234567890123456789",
	TemplateCode: "modeloExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.TestAuth

Verifica se as credenciais do bot configuradas no Composio estão válidas e ativas junto ao Discord, sem alterar nenhum recurso do servidor.

**Quando usar:** Durante a inicialização de um serviço ou em rotinas de diagnóstico para confirmar que a conexão do bot está operante antes de executar ações reais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) TestAuth(ctx context.Context, in TestAuthParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `TestAuthParams` | Sim | Estrutura de entrada vazia exigida pela assinatura do teste de autenticação do bot. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação de autenticação retornada pela ferramenta no Composio e os metadados HTTP da requisição.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O token do bot foi recusado pelo Discord ou revogado no painel de desenvolvedores.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.TestAuth(ctx, discord.TestAuthParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.TriggerTypingIndicator

Exibe temporariamente o aviso de que o bot está digitando em um canal do Discord. O indicador fica visível por alguns segundos para quem acompanha o canal e desaparece assim que o bot publica uma mensagem.

**Quando usar:** Enquanto o sistema processa uma consulta mais demorada ou gera uma resposta automática, sinalizando aos participantes do canal que o bot já está preparando o retorno.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) TriggerTypingIndicator(ctx context.Context, in TriggerTypingIndicatorParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Identificador snowflake do canal onde o aviso de digitação será exibido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução com o registro do Composio e a resposta HTTP da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O canal informado não existe ou o bot não tem permissão para enviar mensagens nele.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.TriggerTypingIndicator(ctx, discord.TriggerTypingIndicatorParams{
	ChannelID: "1234567890123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UnbanUserFromGuild

Retira o banimento de um usuário em um servidor do Discord. O efeito é imediato na lista de banidos: a pessoa volta a poder ingressar no servidor caso receba ou utilize um convite válido, mas não é readicionada automaticamente.

**Quando usar:** Ao revogar uma punição após revisão da moderação ou liberar o retorno de um participante banido por engano.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UnbanUserFromGuild(ctx context.Context, in UnbanUserFromGuildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserID` | `string` | Sim | Identificador do usuário que deixará de ficar banido. |
| `in.GuildID` | `string` | Sim | Identificador do servidor do qual o banimento será retirado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da execução no Composio junto com a resposta HTTP correspondente.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O usuário não consta na lista de banidos do servidor ou o bot não possui permissão para banir e desbanir membros.
- `composio.ErrWriteResponseUnreadable`: O desbanimento pode ter sido concluído mesmo sem resposta legível. Consulte a lista de banidos do servidor antes de chamar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UnbanUserFromGuild(ctx, discord.UnbanUserFromGuildParams{
	GuildID: "1234567890123456789",
	UserID:  "2345678901234567890",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UnpinMessage

Remove uma mensagem da lista de mensagens fixadas de um canal do Discord. A mensagem continua intacta no histórico do canal e visível para os participantes, deixando apenas de aparecer nos destaques fixados.

**Quando usar:** Quando um aviso, comunicado de manutenção ou enquete perde a validade e precisa sair da lista de fixados para liberar espaço a novos destaques.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UnpinMessage(ctx context.Context, in UnpinMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ChannelID` | `string` | Sim | Canal onde a mensagem fixada está publicada. |
| `in.MessageID` | `string` | Sim | Identificador da mensagem que será desafixada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da operação no Composio e os metadados HTTP retornados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A mensagem ou o canal não existe, ou o bot não tem permissão para gerenciar mensagens naquele canal.
- `composio.ErrWriteResponseUnreadable`: A remoção do destaque terminou sem resposta legível. Verifique os itens fixados do canal antes de tentar de novo.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UnpinMessage(ctx, discord.UnpinMessageParams{
	ChannelID: "1234567890123456789",
	MessageID: "3456789012345678901",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateApplication

Atualiza os dados cadastrais de uma aplicação do Discord pelo identificador dela, como descrição, ícone, capa, etiquetas e endereços de interação. Ação marcada como obsoleta na documentação do conjunto de ferramentas do bot no Composio; dê preferência à ação substituta atual.

**Quando usar:** Somente ao manter integrações legadas que ainda dependem dessa ação específica para alterar metadados de uma aplicação no Discord.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateApplication(ctx context.Context, in UpdateApplicationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Icon` | `string` | Não | Ícone da aplicação em Base64 nos formatos PNG, JPEG ou GIF. |
| `in.Tags` | `[]string` | Não | Até 5 palavras-chave descritivas da aplicação, com no máximo 20 caracteres cada. |
| `in.Flags` | `*int64` | Não | Inteiro bitfield com as sinalizações da aplicação. |
| `in.CoverImage` | `string` | Não | Imagem de capa codificada em Base64 nos formatos PNG, JPEG ou GIF. |
| `in.Description` | `string` | Não | Nova descrição pública exibida para a aplicação. |
| `in.ApplicationID` | `string` | Sim | Identificador snowflake da aplicação que receberá as alterações. |
| `in.MaxParticipants` | `*int64` | Não | Limite máximo de participantes em uma atividade incorporada. |
| `in.CustomInstallURL` | `string` | Não | Endereço personalizado para redirecionamento após a autorização. |
| `in.InteractionsEndpointURL` | `string` | Não | URL HTTPS para onde o Discord envia eventos de interação. |
| `in.RoleConnectionsVerificationURL` | `string` | Não | Endereço usado na verificação de conexões de cargo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados atualizados da aplicação no resultado do Composio e a resposta HTTP da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord rejeitou a atualização por identificador inválido, falta de permissão sobre a aplicação ou formato incorreto de imagem ou endereço.
- `composio.ErrWriteResponseUnreadable`: A atualização da aplicação foi enviada sem retorno legível. Confira os dados atuais no portal de desenvolvedores antes de repetir.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateApplication(ctx, discord.UpdateApplicationParams{
	ApplicationID: "1234567890123456789",
	Description:   "Assistente automatizado de suporte da equipe.",
	Tags:          []string{"suporte", "avisos"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateApplicationCommand

Edita nome, descrição, opções, traduções ou permissões de um comando global da aplicação no Discord. Ação marcada como obsoleta no conjunto de ferramentas do bot; prefira atualizar comandos por servidor quando possível.

**Quando usar:** Apenas em fluxos legados que precisam ajustar um comando global já publicado sem recriar o registro do zero.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateApplicationCommand(ctx context.Context, in UpdateApplicationCommandParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Novo nome do comando, com 1 a 32 caracteres. |
| `in.Options` | `[]json.RawMessage` | Não | Lista atualizada de objetos de opções aceitas pelo comando. |
| `in.CommandID` | `string` | Sim | Identificador snowflake do comando que será alterado. |
| `in.Description` | `string` | Não | Texto descritivo atualizado do comando, entre 1 e 100 caracteres. |
| `in.DmPermission` | `*bool` | Não | Define se o comando pode ser usado em mensagens diretas com a aplicação. |
| `in.ApplicationID` | `string` | Sim | Identificador snowflake da aplicação dona do comando. |
| `in.NameLocalizations` | `json.RawMessage` | Não | Mapa JSON de idiomas para traduções do nome do comando. |
| `in.DescriptionLocalizations` | `json.RawMessage` | Não | Mapa JSON de idiomas para traduções da descrição do comando. |
| `in.DefaultMemberPermissions` | `string` | Não | Permissões padrão em formato de string bitfield exigidas dos membros. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o comando atualizado no resultado bruto da ferramenta e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O comando global não existe, pertence a outra aplicação ou recebeu nome e opções fora das regras do Discord.
- `composio.ErrWriteResponseUnreadable`: A edição do comando pode ter sido aplicada mesmo sem resposta legível. Liste os comandos atuais antes de reenviar.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateApplicationCommand(ctx, discord.UpdateApplicationCommandParams{
	ApplicationID: "1234567890123456789",
	CommandID:     "4567890123456789012",
	Name:          "status",
	Description:   "Mostra a situação atual dos serviços.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateApplicationUserRoleConnection

Atualiza o vínculo de conexão de cargo de uma aplicação para o perfil de usuário, ajustando o nome da plataforma externa, o nome de usuário exibido e metadados associados. Ação marcada como obsoleta no conjunto de ferramentas do bot no Composio.

**Quando usar:** Somente em integrações existentes que ainda usam essa ferramenta antiga para sincronizar emblemas e metadados de cargos vinculados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateApplicationUserRoleConnection(ctx context.Context, in UpdateApplicationUserRoleConnectionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Metadata` | `json.RawMessage` | Não | Objeto JSON com pares de chave e valor de metadados personalizados. |
| `in.PlatformName` | `string` | Não | Nome público da plataforma externa exibido no perfil do usuário, até 50 caracteres. |
| `in.ApplicationID` | `string` | Sim | Identificador snowflake da aplicação vinculada à conexão. |
| `in.PlatformUsername` | `string` | Não | Nome de usuário na plataforma externa vinculada, até 100 caracteres. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados atualizados do vínculo de cargo no resultado da ferramenta e a resposta HTTP da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou o vínculo por aplicação inválida, escopo insuficiente ou metadados incompatíveis com o esquema registrado.
- `composio.ErrWriteResponseUnreadable`: A gravação do vínculo terminou sem retorno legível. Consulte a conexão atual antes de reenviar.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateApplicationUserRoleConnection(ctx, discord.UpdateApplicationUserRoleConnectionParams{
	ApplicationID:    "1234567890123456789",
	PlatformName:     "Portal da Comunidade",
	PlatformUsername: "ana.souza",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateAutoModerationRule

Modifica uma regra de automoderação de um servidor do Discord, permitindo ativar ou pausar a regra, alterar filtros, ações automáticas e a lista de cargos ou canais isentos. A nova configuração passa a valer imediatamente sobre as mensagens e alterações de perfil avaliadas pelo servidor.

**Quando usar:** Para ativar ou desativar um filtro de palavras proibidas, incluir um canal de moderação na lista de exceções ou ajustar a punição aplicada automaticamente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateAutoModerationRule(ctx context.Context, in UpdateAutoModerationRuleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Título atualizado da regra, entre 1 e 100 caracteres. |
| `in.Actions` | `[]json.RawMessage` | Não | Ações executadas quando a regra dispara, no máximo 5 itens. |
| `in.Enabled` | `*bool` | Não | Indica se a regra permanece ativa ou desativada. |
| `in.RuleID` | `string` | Sim | Identificador snowflake da regra de moderação automática a editar. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor que contém a regra. |
| `in.EventType` | `*int64` | Não | Tipo de evento monitorado: 1 para envio de mensagem e 2 para atualização de membro. |
| `in.ExemptRoles` | `[]string` | Não | Cargos isentos da regra, com limite de 20 identificadores. |
| `in.ExemptChannels` | `[]string` | Não | Canais ignorados pela regra, com limite de 50 identificadores. |
| `in.TriggerMetadata` | `json.RawMessage` | Não | Objeto JSON com parâmetros extras específicos do gatilho da regra. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a regra de automoderação atualizada no resultado da ferramenta e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A regra ou o servidor não foi encontrado, o bot não tem permissão para gerenciar o servidor ou as ações informadas violam os limites da automoderação.
- `composio.ErrWriteResponseUnreadable`: A atualização da regra foi recebida sem corpo legível. Confira a regra no servidor antes de aplicar outra alteração.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
enabled := true
res, _, err := botClient.UpdateAutoModerationRule(ctx, discord.UpdateAutoModerationRuleParams{
	GuildID:        "1234567890123456789",
	RuleID:         "5678901234567890123",
	Name:           "Bloqueio de links externos",
	Enabled:        &enabled,
	ExemptChannels: []string{"6789012345678901234"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateChannel

Altera as configurações de um canal do Discord, como nome, descrição do assunto, modo lento, categoria pai, restrição de idade, limite de participantes em voz ou opções padrão de fórum e tópicos. As mudanças ficam visíveis imediatamente para todos os membros com acesso ao canal.

**Quando usar:** Ao renomear um canal, atualizar o texto de orientação no topo, ativar modo lento durante picos de mensagens ou mover o canal para outra categoria.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateChannel(ctx context.Context, in UpdateChannelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Novo nome do canal, entre 1 e 100 caracteres. |
| `in.Nsfw` | `*bool` | Não | Marca se o canal exige restrição de idade. |
| `in.Type` | `*int64` | Não | Tipo do canal; apenas a conversão entre texto (0) e anúncios (5) é aceita. |
| `in.Flags` | `*int64` | Não | Bitfield inteiro com sinalizações do canal. |
| `in.Topic` | `string` | Não | Descrição do canal, até 1024 caracteres em texto ou anúncios e até 4096 em fórum ou mídia. |
| `in.Bitrate` | `*int64` | Não | Taxa de bits de áudio em bits por segundo para canais de voz ou palco, entre 8000 e 384000. |
| `in.Position` | `*int64` | Não | Posição numérica usada para ordenar o canal dentro do servidor. |
| `in.ParentID` | `string` | Não | Categoria pai do canal; envie nulo para removê-lo da categoria. |
| `in.ChannelID` | `string` | Sim | Identificador único do canal que será modificado. |
| `in.RtcRegion` | `string` | Não | Região de voz escolhida; deixe nulo para seleção automática. |
| `in.UserLimit` | `*int64` | Não | Quantidade máxima de pessoas em um canal de voz: 0 para ilimitado ou de 1 a 99. |
| `in.AvailableTags` | `[]json.RawMessage` | Não | Etiquetas disponíveis em canais de fórum ou mídia, até 20 itens. |
| `in.DefaultSortOrder` | `*int64` | Não | Ordenação padrão dos tópicos do fórum: 0 por atividade recente ou 1 por data de criação. |
| `in.VideoQualityMode` | `*int64` | Não | Qualidade de vídeo da câmera: 1 para automático ou 2 para 720p. |
| `in.RateLimitPerUser` | `*int64` | Não | Tempo de espera do modo lento por usuário em segundos, de 0 a 21600. |
| `in.DefaultForumLayout` | `*int64` | Não | Layout padrão do fórum: 0 não definido, 1 lista ou 2 galeria. |
| `in.PermissionOverwrites` | `[]json.RawMessage` | Não | Sobrescritas de permissão específicas do canal para cargos e membros. |
| `in.DefaultReactionEmoji` | `json.RawMessage` | Não | Emoji padrão sugerido para reações em publicações de fórum. |
| `in.DefaultAutoArchiveDuration` | `*int64` | Não | Tempo padrão em minutos para arquivamento automático de threads: 60, 1440, 4320 ou 10080. |
| `in.DefaultThreadRateLimitPerUser` | `*int64` | Não | Intervalo inicial de modo lento em segundos para novas threads, de 0 a 21600. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados atualizados do canal no resultado da ferramenta e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O bot não tem permissão para gerenciar canais, o canal não existe ou algum campo informado não se aplica ao tipo daquele canal.
- `composio.ErrWriteResponseUnreadable`: O ajuste no canal retornou sem corpo legível. Leia as configurações atuais do canal antes de reenviar.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
slowmode := int64(15)
res, _, err := botClient.UpdateChannel(ctx, discord.UpdateChannelParams{
	ChannelID:        "1234567890123456789",
	Name:             "avisos-gerais",
	Topic:            "Comunicados oficiais sobre atualizações e agenda da semana.",
	RateLimitPerUser: &slowmode,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateGuild

Modifica configurações gerais de um servidor do Discord, incluindo nome, descrição, idioma preferencial, nível de verificação, filtro de conteúdo, canais de sistema e regras ou imagens de identidade. As alterações afetam o servidor inteiro para todos os membros.

**Quando usar:** Em rotinas de governança para padronizar nome, idioma, nível de segurança ou canais institucionais de um servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateGuild(ctx context.Context, in UpdateGuildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Icon` | `string` | Não | URL de dados em Base64 de uma imagem 128x128 para o ícone do servidor. |
| `in.Name` | `string` | Não | Novo nome do servidor, entre 2 e 100 caracteres. |
| `in.Banner` | `string` | Não | Imagem 16:9 em Base64 para o banner do servidor; exige o recurso BANNER. |
| `in.Region` | `string` | Não | Região de voz do servidor, mantida apenas por compatibilidade por estar obsoleta. |
| `in.Splash` | `string` | Não | Imagem 16:9 em Base64 para o fundo de convite; exige o recurso INVITE_SPLASH. |
| `in.Features` | `[]string` | Não | Lista de recursos do servidor a habilitar. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor que será atualizado. |
| `in.OwnerID` | `string` | Não | Identificador do usuário que receberá a propriedade do servidor. |
| `in.AfkTimeout` | `*int64` | Não | Tempo de inatividade em segundos antes de mover o membro: 60, 300, 900, 1800 ou 3600. |
| `in.Description` | `string` | Não | Texto descritivo atualizado do servidor. |
| `in.HomeHeader` | `string` | Não | Imagem em Base64 para o cabeçalho da página inicial; exige o recurso COMMUNITY. |
| `in.AfkChannelID` | `string` | Não | Canal de voz para membros inativos; envie nulo para desativar. |
| `in.DiscoverySplash` | `string` | Não | Imagem em Base64 para a tela de descoberta; exige o recurso DISCOVERABLE. |
| `in.PreferredLocale` | `string` | Não | Idioma preferencial usado em avisos do Discord e na descoberta do servidor. |
| `in.RulesChannelID` | `string` | Não | Canal destinado às regras do servidor; exige o recurso COMMUNITY e aceita nulo para desativar. |
| `in.SystemChannelID` | `string` | Não | Canal que recebe avisos automáticos do servidor; nulo desativa. |
| `in.VerificationLevel` | `*int64` | Não | Nível de verificação exigido: 0 nenhum, 1 baixo, 2 médio, 3 alto ou 4 muito alto. |
| `in.SystemChannelFlags` | `*int64` | Não | Bitfield inteiro com sinalizações do canal do sistema. |
| `in.ExplicitContentFilter` | `*int64` | Não | Filtro de conteúdo explícito: 0 desativado, 1 membros sem cargo ou 2 todos os membros. |
| `in.SafetyAlertsChannelID` | `string` | Não | Canal para alertas de segurança do Discord; nulo desativa. |
| `in.PublicUpdatesChannelID` | `string` | Não | Canal para avisos oficiais do Discord aos administradores; nulo desativa. |
| `in.PremiumProgressBarEnabled` | `*bool` | Não | Define se a barra de progresso de impulsos do servidor fica visível. |
| `in.DefaultMessageNotifications` | `*int64` | Não | Notificação padrão de mensagens: 0 para todas ou 1 apenas para menções. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o estado atualizado do servidor no resultado da ferramenta e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O bot não possui permissão para gerenciar o servidor, ou tentou configurar recursos que exigem modo comunidade ou nível de impulso superior.
- `composio.ErrWriteResponseUnreadable`: As configurações do servidor podem ter sido salvas sem resposta legível. Verifique os dados do servidor antes de repetir.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateGuild(ctx, discord.UpdateGuildParams{
	GuildID:         "1234567890123456789",
	Name:            "Comunidade de Engenharia",
	Description:     "Espaço para troca técnica, avisos e eventos da equipe.",
	PreferredLocale: "pt-BR",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateGuildApplicationCommand

Atualiza nome, descrição, opções, traduções ou permissões de um comando de barra específico de um servidor no Discord. A mudança passa a aparecer no menu de comandos daquele servidor para quem tem permissão de uso.

**Quando usar:** Ao revisar a descrição, os parâmetros ou as restrições de um comando exclusivo de um servidor sem precisar apagá-lo e recriá-lo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateGuildApplicationCommand(ctx context.Context, in UpdateGuildApplicationCommandParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Novo nome do comando, entre 1 e 32 caracteres. |
| `in.Options` | `[]json.RawMessage` | Não | Lista atualizada de opções e parâmetros do comando. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor onde o comando está registrado. |
| `in.CommandID` | `string` | Sim | Identificador snowflake do comando de servidor a atualizar. |
| `in.Description` | `string` | Não | Nova descrição do comando, entre 1 e 100 caracteres. |
| `in.DmPermission` | `*bool` | Não | Controla se o comando fica acessível em mensagens diretas. |
| `in.ApplicationID` | `string` | Sim | Identificador snowflake da aplicação responsável pelo comando. |
| `in.NameLocalizations` | `json.RawMessage` | Não | Dicionário JSON com traduções do nome por código de idioma. |
| `in.DescriptionLocalizations` | `json.RawMessage` | Não | Dicionário JSON com traduções da descrição por código de idioma. |
| `in.DefaultMemberPermissions` | `string` | Não | String bitfield com as permissões padrão para uso do comando. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o comando atualizado no resultado da execução e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O comando, a aplicação ou o servidor não foi encontrado, ou o nome e as opções informadas não respeitam o formato exigido pelo Discord.
- `composio.ErrWriteResponseUnreadable`: A edição do comando do servidor concluiu sem resposta legível. Consulte a lista de comandos do servidor antes de reenviar.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateGuildApplicationCommand(ctx, discord.UpdateGuildApplicationCommandParams{
	ApplicationID: "1234567890123456789",
	GuildID:       "2345678901234567890",
	CommandID:     "3456789012345678901",
	Name:          "agenda",
	Description:   "Lista os próximos encontros marcados neste servidor.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateGuildEmoji

Renomeia um emoji personalizado do servidor ou altera a lista de cargos autorizados a utilizá-lo. A atualização muda imediatamente como o emoji aparece no seletor e quem pode enviá-lo nas conversas.

**Quando usar:** Para corrigir o nome de um emoji personalizado ou restringir seu uso a cargos específicos do servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateGuildEmoji(ctx context.Context, in UpdateGuildEmojiParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Novo nome do emoji, entre 2 e 32 caracteres. |
| `in.Roles` | `[]string` | Não | Lista de identificadores de cargos autorizados a usar este emoji. |
| `in.EmojiID` | `string` | Sim | Identificador do emoji personalizado que será alterado. |
| `in.GuildID` | `string` | Sim | Identificador do servidor onde o emoji está cadastrado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados atualizados do emoji no resultado da ferramenta e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O emoji não existe no servidor, o nome está fora do padrão permitido ou o bot não tem permissão para gerenciar expressões.
- `composio.ErrWriteResponseUnreadable`: A alteração do emoji retornou sem resposta legível. Verifique os emojis do servidor antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateGuildEmoji(ctx, discord.UpdateGuildEmojiParams{
	GuildID: "1234567890123456789",
	EmojiID: "7890123456789012345",
	Name:    "selo_aprovado",
	Roles:   []string{"8901234567890123456"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateGuildMember

Modifica atributos de um membro dentro de um servidor do Discord, como apelido, conjunto completo de cargos, silenciamento ou ensurdecimento em canais de voz, transferência para outro canal de voz ou castigo temporário. As alterações aplicam efeito imediato de acesso e moderação sobre o membro.

**Quando usar:** Para atualizar o apelido de um participante, sincronizar cargos vindos de outro sistema, mover alguém de sala de voz ou aplicar castigo temporário em moderação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateGuildMember(ctx context.Context, in UpdateGuildMemberParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Deaf` | `*bool` | Não | Silencia o áudio recebido pelo membro em canais de voz do servidor. |
| `in.Mute` | `*bool` | Não | Bloqueia o microfone do membro em canais de voz do servidor. |
| `in.Nick` | `string` | Não | Novo apelido exibido para o membro neste servidor. |
| `in.Flags` | `*int64` | Não | Inteiro bitfield com as sinalizações do membro no servidor. |
| `in.Roles` | `[]string` | Não | Lista completa de identificadores de cargos atribuídos ao membro. |
| `in.UserID` | `string` | Sim | Identificador snowflake do usuário cujos atributos no servidor serão atualizados. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor ao qual o membro pertence. |
| `in.ChannelID` | `string` | Não | Canal de voz de destino para mover o membro conectado. |
| `in.CommunicationDisabledUntil` | `string` | Não | Data e hora em formato ISO 8601 até quando o castigo temporário permanece ativo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o registro atualizado do membro no servidor e a resposta HTTP retornada pelo Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O membro está acima do bot na hierarquia de cargos, não pertence ao servidor ou o bot não tem a permissão correspondente (como gerenciar apelidos, cargos ou moderar membros).
- `composio.ErrWriteResponseUnreadable`: A edição do membro terminou sem corpo legível. Consulte o perfil do membro no servidor antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateGuildMember(ctx, discord.UpdateGuildMemberParams{
	GuildID: "1234567890123456789",
	UserID:  "2345678901234567890",
	Nick:    "Carlos - Suporte",
	Roles:   []string{"9012345678901234567"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateGuildRole

Altera nome, cor, destaque na lista de membros, permissão de menção, ícone ou permissões de um cargo existente no servidor. As novas permissões e a aparência atualizada passam a valer de imediato para todos os membros que possuem esse cargo.

**Quando usar:** Ao revisar permissões de um grupo, ajustar a cor de identificação na barra lateral ou liberar que um cargo possa ser mencionado nos canais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateGuildRole(ctx context.Context, in UpdateGuildRoleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Icon` | `string` | Não | Novo ícone do cargo em dados de imagem Base64. |
| `in.Name` | `string` | Não | Novo nome do cargo, até 100 caracteres. |
| `in.Color` | `*int64` | Não | Cor do cargo representada como inteiro de valor hexadecimal; use 0 para remover a cor. |
| `in.Hoist` | `*bool` | Não | Exibe os membros com este cargo separados na lista lateral. |
| `in.RoleID` | `string` | Sim | Identificador snowflake do cargo que será alterado. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor onde o cargo existe. |
| `in.Mentionable` | `*bool` | Não | Permite que qualquer pessoa mencione o cargo nas mensagens. |
| `in.Permissions` | `string` | Não | String bitfield com as novas permissões concedidas ao cargo. |
| `in.UnicodeEmoji` | `string` | Não | Emoji Unicode usado como ícone do cargo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o cargo atualizado dentro do resultado da ferramenta e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O cargo está acima ou na mesma posição do cargo mais alto do bot, não existe no servidor ou o bot não possui permissão para gerenciar cargos.
- `composio.ErrWriteResponseUnreadable`: A atualização do cargo pode ter sido concluída sem resposta legível. Confira o cargo no servidor antes de repetir.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
color := int64(0x16A34A)
hoist := true
res, _, err := botClient.UpdateGuildRole(ctx, discord.UpdateGuildRoleParams{
	GuildID: "1234567890123456789",
	RoleID:  "9012345678901234567",
	Name:    "Plantão Técnico",
	Color:   &color,
	Hoist:   &hoist,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateGuildScheduledEvent

Edita um evento agendado do servidor no Discord, permitindo mudar título, descrição, horários de início e fim, canal, local externo, capa ou estado do evento (como iniciar, concluir ou cancelar). As alterações ficam visíveis no calendário de eventos do servidor para os membros.

**Quando usar:** Para remarcar uma live ou encontro da comunidade, atualizar o tema descrito ou alterar o andamento do evento quando ele começar ou for cancelado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateGuildScheduledEvent(ctx context.Context, in UpdateGuildScheduledEventParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Título do evento agendado, entre 1 e 100 caracteres. |
| `in.Image` | `string` | Não | Imagem de capa enviada como data URI em Base64. |
| `in.Status` | `*int64` | Não | Situação do evento: 1 agendado, 2 ativo, 3 concluído ou 4 cancelado. |
| `in.EventID` | `string` | Sim | Identificador snowflake do evento agendado a modificar. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor ao qual o evento pertence. |
| `in.ChannelID` | `string` | Não | Canal onde o evento acontecerá. |
| `in.Description` | `string` | Não | Texto descritivo do evento, entre 1 e 1000 caracteres. |
| `in.EntityType` | `*int64` | Não | Modalidade do evento: 1 palco, 2 canal de voz ou 3 externo. |
| `in.PrivacyLevel` | `*int64` | Não | Nível de privacidade definido para o evento. |
| `in.EntityMetadata` | `json.RawMessage` | Não | Objeto JSON com metadados complementares, como local externo. |
| `in.ScheduledEndTime` | `string` | Não | Data e hora de término do evento em formato ISO 8601. |
| `in.ScheduledStartTime` | `string` | Não | Data e hora de início do evento em formato ISO 8601. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados atualizados do evento agendado no resultado do Composio e a resposta HTTP da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O evento não existe, a mudança de estado é inválida para a fase atual ou o bot não tem permissão para gerenciar eventos no servidor.
- `composio.ErrWriteResponseUnreadable`: A edição do evento terminou sem corpo legível. Verifique a agenda do servidor antes de enviar a alteração de novo.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateGuildScheduledEvent(ctx, discord.UpdateGuildScheduledEventParams{
	GuildID:            "1234567890123456789",
	EventID:            "4567890123456789012",
	Name:               "Encontro semanal de arquitetura",
	Description:        "Revisão de escolhas técnicas e espaço aberto para dúvidas.",
	ScheduledStartTime: "2027-02-10T19:00:00Z",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateGuildSticker

Atualiza o nome, a descrição ou o emoji de referência de uma figurinha personalizada do servidor. Os novos dados aparecem imediatamente no seletor e na busca de figurinhas para os membros do servidor.

**Quando usar:** Quando uma figurinha cadastrada no servidor precisa de nome mais claro, descrição corrigida ou associação a outro emoji para facilitar a busca.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateGuildSticker(ctx context.Context, in UpdateGuildStickerParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Novo nome da figurinha, entre 2 e 30 caracteres. |
| `in.Tags` | `string` | Não | Nome no Discord de um emoji Unicode que representa a expressão da figurinha, entre 2 e 200 caracteres. |
| `in.GuildID` | `string` | Sim | Identificador do servidor onde a figurinha está registrada. |
| `in.StickerID` | `string` | Sim | Identificador da figurinha que será editada. |
| `in.Description` | `string` | Não | Nova descrição da figurinha, entre 2 e 100 caracteres. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os metadados atualizados da figurinha no resultado da ferramenta e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A figurinha não foi encontrada no servidor, os campos ultrapassam o limite permitido ou o bot não tem permissão para gerenciar expressões.
- `composio.ErrWriteResponseUnreadable`: A atualização da figurinha ocorreu sem retorno legível. Confira o catálogo de figurinhas do servidor antes de reenviar.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateGuildSticker(ctx, discord.UpdateGuildStickerParams{
	GuildID:     "1234567890123456789",
	StickerID:   "5678901234567890123",
	Name:        "bom_trabalho",
	Description: "Figurinha usada para comemorar entregas concluídas.",
	Tags:        "tada",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateGuildTemplate

Altera o nome ou a descrição de um modelo de servidor já existente no Discord sem sincronizar novamente a estrutura de canais e cargos. Os novos textos aparecem para quem abrir o link do modelo.

**Quando usar:** Para renomear um modelo de servidor ou atualizar sua descrição explicativa antes de compartilhá-lo com outras equipes.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateGuildTemplate(ctx context.Context, in UpdateGuildTemplateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Novo nome do modelo; quando omitido, preserva o nome atual. |
| `in.GuildID` | `string` | Sim | Identificador do servidor dono do modelo. |
| `in.Description` | `string` | Não | Nova descrição do modelo; quando omitida, mantém o texto atual. |
| `in.TemplateCode` | `string` | Sim | Código único do modelo de servidor a ser atualizado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o modelo atualizado no resultado da execução e os metadados HTTP da resposta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O código do modelo não pertence ao servidor informado ou o bot não possui permissão para gerenciar o servidor.
- `composio.ErrWriteResponseUnreadable`: Os dados do modelo podem ter sido atualizados sem corpo legível. Consulte o modelo no servidor antes de repetir.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateGuildTemplate(ctx, discord.UpdateGuildTemplateParams{
	GuildID:      "1234567890123456789",
	TemplateCode: "modeloExemplo01",
	Name:         "Estrutura padrão de projetos",
	Description:  "Canais de avisos, dúvidas e acompanhamento de entregas.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateGuildWelcomeScreen

Ativa, desativa ou edita a tela de boas-vindas de um servidor comunitário, definindo o texto de apresentação e os canais destacados para recém-chegados. A nova tela passa a ser exibida imediatamente a quem entra no servidor.

**Quando usar:** Ao revisar a recepção de novos participantes, trocar os canais sugeridos na entrada ou desativar temporariamente a tela de boas-vindas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateGuildWelcomeScreen(ctx context.Context, in UpdateGuildWelcomeScreenParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Enabled` | `*bool` | Não | Ativa ou desativa a exibição da tela de boas-vindas. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor cuja tela será atualizada. |
| `in.Description` | `string` | Não | Texto de apresentação do servidor exibido na tela de boas-vindas. |
| `in.WelcomeChannels` | `[]json.RawMessage` | Não | Lista de até 5 canais recomendados exibidos na tela de boas-vindas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a configuração atualizada da tela de boas-vindas no resultado do Composio e a resposta HTTP da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O servidor não tem o modo comunidade habilitado, os canais sugeridos são inválidos ou o bot não tem permissão para gerenciar o servidor.
- `composio.ErrWriteResponseUnreadable`: A alteração da tela de boas-vindas terminou sem resposta legível. Confira o painel do servidor antes de enviar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
enabled := true
res, _, err := botClient.UpdateGuildWelcomeScreen(ctx, discord.UpdateGuildWelcomeScreenParams{
	GuildID:     "1234567890123456789",
	Enabled:     &enabled,
	Description: "Boas-vindas ao servidor. Comece lendo os avisos e escolhendo seus canais.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateGuildWidgetSettings

Habilita ou desabilita o widget público do servidor no Discord e define qual canal será usado para gerar o convite exibido no widget. Quando ativo, o resumo do servidor fica acessível publicamente para incorporação externa.

**Quando usar:** Para ligar o widget em um site institucional, apontar o convite para um canal de recepção ou desligar a exposição pública do servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateGuildWidgetSettings(ctx context.Context, in UpdateGuildWidgetSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Enabled` | `*bool` | Não | Habilita quando verdadeiro ou desabilita quando falso o widget do servidor. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor cujas configurações de widget serão alteradas. |
| `in.ChannelID` | `string` | Não | Canal usado nos convites gerados pelo widget; envie nulo para limpar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve as configurações atualizadas do widget no resultado da ferramenta e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O bot não tem permissão para gerenciar o servidor ou o canal escolhido para convite não pertence ao servidor.
- `composio.ErrWriteResponseUnreadable`: A configuração do widget foi enviada sem resposta legível. Verifique as opções de widget do servidor antes de repetir.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
enabled := true
res, _, err := botClient.UpdateGuildWidgetSettings(ctx, discord.UpdateGuildWidgetSettingsParams{
	GuildID:   "1234567890123456789",
	Enabled:   &enabled,
	ChannelID: "6789012345678901234",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateMessage

Edita o texto, cartões ricos, componentes interativos, anexos mantidos ou opções de exibição de uma mensagem já publicada pelo bot em um canal. A versão editada substitui o conteúdo anterior na hora para todos os membros que visualizam o canal, exibindo o selo de editada.

**Quando usar:** Para corrigir uma informação enviada pelo bot, atualizar o progresso de uma tarefa em andamento ou remover botões interativos após o encerramento de uma ação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateMessage(ctx context.Context, in UpdateMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Flags` | `*int64` | Não | Sinalizações da mensagem em bitfield, como 4 para suprimir embeds. |
| `in.Embeds` | `[]json.RawMessage` | Não | Lista de até 10 objetos embed exibidos na mensagem. |
| `in.Content` | `string` | Não | Novo texto da mensagem, com limite de 2000 caracteres. |
| `in.ChannelID` | `string` | Sim | Identificador do canal onde a mensagem está publicada. |
| `in.Components` | `[]json.RawMessage` | Não | Componentes interativos da mensagem, como botões e menus de seleção. |
| `in.MessageID` | `string` | Sim | Identificador da mensagem que será editada. |
| `in.Attachments` | `[]json.RawMessage` | Não | Lista de anexos mantidos ou com metadados atualizados na mensagem. |
| `in.AllowedMentions` | `json.RawMessage` | Não | Objeto JSON que define quais menções disparam notificações. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a mensagem atualizada no resultado bruto do Composio e a resposta HTTP da chamada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O bot tentou editar uma mensagem de outro autor, a mensagem foi apagada ou o texto ultrapassa o limite do Discord.
- `composio.ErrWriteResponseUnreadable`: A edição da mensagem pode ter sido aplicada sem resposta legível. Consulte a mensagem no canal antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateMessage(ctx, discord.UpdateMessageParams{
	ChannelID: "1234567890123456789",
	MessageID: "3456789012345678901",
	Content:   "Manutenção encerrada. Todos os sistemas voltaram a operar normalmente.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateMyApplication

Atualiza os metadados da própria aplicação autenticada do bot no Discord, como descrição, ícone, capa, etiquetas e endereços de interação. O Composio sinaliza esta ação como descontinuada e recomenda migrar para a alternativa vigente.

**Quando usar:** Somente ao manter automações antigas que atualizam o perfil da própria aplicação usando essa ação legada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateMyApplication(ctx context.Context, in UpdateMyApplicationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Icon` | `string` | Não | Ícone da aplicação em Base64 nos formatos PNG, JPEG ou GIF. |
| `in.Tags` | `[]string` | Não | Até 5 tags descritivas da aplicação, com até 20 caracteres cada. |
| `in.Flags` | `*int64` | Não | Valor inteiro bitfield das sinalizações da aplicação. |
| `in.CoverImage` | `string` | Não | Imagem de capa em Base64 nos formatos PNG, JPEG ou GIF. |
| `in.Description` | `string` | Não | Nova descrição pública da aplicação. |
| `in.MaxParticipants` | `*int64` | Não | Número máximo de participantes em atividades incorporadas. |
| `in.CustomInstallURL` | `string` | Não | URL personalizada usada no redirecionamento após a autorização. |
| `in.InteractionsEndpointURL` | `string` | Não | URL HTTPS configurada para receber eventos de interação do Discord. |
| `in.RoleConnectionsVerificationURL` | `string` | Não | URL utilizada na verificação de conexões de cargo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados atualizados da aplicação autenticada no resultado da ferramenta e a resposta HTTP do Composio.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a atualização por formato inválido nos campos enviados ou restrição de permissão da aplicação.
- `composio.ErrWriteResponseUnreadable`: A gravação dos dados da aplicação terminou sem corpo legível. Confira o perfil atual no portal de desenvolvedores antes de reenviar.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateMyApplication(ctx, discord.UpdateMyApplicationParams{
	Description: "Bot de notificações e acompanhamento de operações.",
	Tags:        []string{"operacoes", "alertas"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateMyGuildMember

Altera o apelido do próprio bot dentro de um servidor específico do Discord, sem modificar o nome global da conta em outros servidores. Todos os membros daquele servidor passam a ver o novo apelido na lista lateral e nas mensagens publicadas pelo bot.

**Quando usar:** Útil para adaptar a identificação do bot ao contexto de cada comunidade, como exibir o nome do setor ou do projeto atendido naquele servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateMyGuildMember(ctx context.Context, in UpdateMyGuildMemberParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Nick` | `string` | Não | Novo apelido adotado pelo bot dentro do servidor. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor onde o apelido do bot será alterado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o registro atualizado do membro do bot em JSON, o identificador de execução no Composio, a resposta HTTP da chamada e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O servidor não foi encontrado, o apelido ultrapassa o limite permitido ou o bot não tem permissão para alterar o próprio apelido nesse servidor.
- `composio.ErrWriteResponseUnreadable`: A requisição foi enviada, mas a resposta voltou ilegível e não há nova tentativa automática. Verifique o apelido atual do bot no servidor antes de repetir a chamada.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateMyGuildMember(context.Background(), discord.UpdateMyGuildMemberParams{
	GuildID: "123456789012345678",
	Nick:    "Suporte Exemplo",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateMyUser

Atualiza o nome de usuário ou a foto de perfil global da conta do bot no Discord, refletindo a alteração para todos os servidores onde ele está instalado. Ação marcada como obsoleta na documentação do Composio; prefira a alternativa atual recomendada quando disponível.

**Quando usar:** Em rotinas legadas de manutenção ou troca de identidade visual global do bot enquanto o fluxo não migra para a ação substituta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateMyUser(ctx context.Context, in UpdateMyUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Avatar` | `string` | Não | Imagem do novo avatar em Base64 no formato data URI, como data:image/png;base64,... |
| `in.Username` | `string` | Não | Novo nome de usuário exibido para o bot. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o perfil atualizado da conta do bot em JSON com o identificador de log no Composio, além da resposta HTTP e de um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Discord rejeitou o nome informado, o formato da imagem do avatar é inválido ou o limite de alterações de perfil foi atingido.
- `composio.ErrWriteResponseUnreadable`: Não foi possível ler o retorno da atualização de perfil. Confira no Discord se o nome ou o avatar do bot já mudaram antes de reenviar.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateMyUser(context.Background(), discord.UpdateMyUserParams{
	Username: "BotExemplo",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateOriginalWebhookMessage

Edita a mensagem inicial publicada por um webhook ou resposta de interação, permitindo trocar texto, cartões incorporados, botões, anexos e regras de menção. Quem acompanha o canal ou tópico onde a publicação original aparece passa a ver o conteúdo revisado imediatamente.

**Quando usar:** Depois de publicar um aviso temporário de processamento via webhook e precisar substituir o texto pelo resultado final no mesmo cartão, sem enviar uma nova mensagem.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateOriginalWebhookMessage(ctx context.Context, in UpdateOriginalWebhookMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Flags` | `*int64` | Não | Inteiro bitfield com as sinalizações da mensagem. |
| `in.Embeds` | `[]json.RawMessage` | Não | Até 10 embeds que substituem os existentes. |
| `in.Content` | `string` | Não | Texto atualizado da mensagem, até 2000 caracteres. |
| `in.ThreadID` | `string` | Não | Identificador da thread onde a mensagem foi publicada, quando aplicável. |
| `in.Components` | `[]json.RawMessage` | Não | Componentes interativos que substituem os botões e menus atuais. |
| `in.WebhookID` | `string` | Sim | Identificador do webhook ou da aplicação emissora. |
| `in.Attachments` | `[]json.RawMessage` | Não | Lista de anexos preservados ou atualizados na mensagem. |
| `in.WebhookToken` | `string` | Sim | Token secreto do webhook ou da interação. |
| `in.AllowedMentions` | `json.RawMessage` | Não | Regras JSON que controlam quais menções geram notificação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a mensagem revisada em JSON (com o token do webhook removido por segurança), o identificador de log no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O identificador ou o token do webhook é inválido, a mensagem original não existe mais ou o texto excede 2000 caracteres.
- `composio.ErrWriteResponseUnreadable`: O retorno da edição chegou corrompido ou incompleto. Abra o canal no Discord para checar se o texto original já foi atualizado antes de tentar outra vez.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateOriginalWebhookMessage(context.Background(), discord.UpdateOriginalWebhookMessageParams{
	WebhookID:    "123456789012345678",
	WebhookToken: "token_webhook_exemplo",
	Content:      "Relatório concluído sem pendências.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateSelfVoiceState

Altera o estado de voz do próprio bot em um canal de palco de um servidor, podendo silenciá-lo, liberar a fala ou registrar um pedido para subir ao palco. Todos os participantes conectados naquele canal de palco percebem a mudança na hora.

**Quando usar:** Durante eventos ao vivo ou transmissões automatizadas em canais de palco nos quais o bot precisa entrar na fila de fala ou voltar para a plateia.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateSelfVoiceState(ctx context.Context, in UpdateSelfVoiceStateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor onde o canal de palco está. |
| `in.Suppress` | `*bool` | Não | Indica se o bot fica silenciado na plateia do palco. |
| `in.ChannelID` | `string` | Não | Identificador do canal de palco conectado. |
| `in.RequestToSpeakTimestamp` | `string` | Não | Carimbo de data e hora ISO 8601 usado para pedir a palavra no palco. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação da mudança de estado em JSON, o identificador de execução no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O servidor ou canal de palco não foi encontrado, o bot não está conectado à sessão de voz ou não possui permissão para falar no palco.
- `composio.ErrWriteResponseUnreadable`: A atualização de voz foi despachada sem confirmação legível. Observe o ícone do bot no canal de palco antes de disparar nova alteração.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
suppress := true
res, _, err := botClient.UpdateSelfVoiceState(context.Background(), discord.UpdateSelfVoiceStateParams{
	GuildID:   "123456789012345678",
	ChannelID: "234567890123456789",
	Suppress:  &suppress,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateVoiceState

Modifica o estado de voz de outro membro em um canal de palco de um servidor, movendo a pessoa para a plateia silenciada ou convidando-a para falar no palco. A mudança altera imediatamente o estado do microfone daquele participante para todos que ouvem o canal.

**Quando usar:** Na moderação de encontros e painéis em canais de palco, quando o fluxo precisa liberar a fala de um convidado ou silenciar rapidamente um participante.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateVoiceState(ctx context.Context, in UpdateVoiceStateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserID` | `string` | Sim | Identificador snowflake do usuário cujo estado de voz será modificado. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor correspondente. |
| `in.Suppress` | `*bool` | Não | Define se o usuário será silenciado no palco. |
| `in.ChannelID` | `string` | Não | Identificador do canal de palco onde o usuário está participando. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado da moderação de voz em JSON, o identificador de log no Composio, a resposta HTTP da chamada e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O membro não está no canal de palco indicado, o servidor é inválido ou o bot não tem permissão de moderação de palco.
- `composio.ErrWriteResponseUnreadable`: A chamada não tem repetição automática e a resposta voltou ilegível. Confira no canal de palco se o participante já mudou de posição antes de repetir.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
suppress := false
res, _, err := botClient.UpdateVoiceState(context.Background(), discord.UpdateVoiceStateParams{
	GuildID:   "123456789012345678",
	UserID:    "345678901234567890",
	ChannelID: "234567890123456789",
	Suppress:  &suppress,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateWebhook

Altera o nome padrão, a imagem de avatar ou o canal de destino de um webhook usando as permissões do bot no servidor. Quando o canal muda, todas as mensagens futuras disparadas por aquele webhook passam a aparecer para quem tem acesso ao novo canal.

**Quando usar:** Ao reorganizar os canais de um servidor e redirecionar notificações existentes para outro canal ou padronizar o nome e o ícone exibidos nas integrações.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateWebhook(ctx context.Context, in UpdateWebhookParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Novo nome padrão exibido pelo webhook. |
| `in.Avatar` | `string` | Não | Data URI com a imagem atualizada do avatar do webhook. |
| `in.ChannelID` | `string` | Não | Identificador do novo canal para onde o webhook será movido. |
| `in.WebhookID` | `string` | Sim | Identificador único do webhook a atualizar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o objeto completo do webhook atualizado em JSON (mantendo o token por se tratar de gestão direta de webhook), o identificador de log, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O webhook ou o canal de destino não existe, o nome é inválido ou o bot não tem permissão para gerenciar webhooks nesse servidor.
- `composio.ErrWriteResponseUnreadable`: A resposta da alteração do webhook não pôde ser lida. Consulte os dados atuais do webhook antes de enviar os ajustes de novo.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateWebhook(context.Background(), discord.UpdateWebhookParams{
	WebhookID: "123456789012345678",
	Name:      "Alertas de Deploy",
	ChannelID: "234567890123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateWebhookByToken

Atualiza o nome padrão ou o avatar de um webhook autenticando com o identificador e o token do próprio webhook, sem depender de permissões do bot no servidor e sem trocar o canal vinculado.

**Quando usar:** Quando um serviço externo dispõe apenas do identificador e do token do webhook e precisa ajustar o nome ou a imagem exibida nas próximas notificações.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateWebhookByToken(ctx context.Context, in UpdateWebhookByTokenParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Name` | `string` | Não | Novo nome padrão do webhook, entre 1 e 80 caracteres. |
| `in.Avatar` | `string` | Não | Data URI com a nova imagem de avatar do webhook. |
| `in.WebhookID` | `string` | Sim | Identificador único do webhook a modificar. |
| `in.WebhookToken` | `string` | Sim | Token de autorização do webhook. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve os dados atualizados do webhook em JSON, o identificador de execução no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O token do webhook não confere, o webhook foi removido ou o nome informado está fora do limite de 1 a 80 caracteres.
- `composio.ErrWriteResponseUnreadable`: Não houve retorno legível após o envio. Verifique o nome e o avatar do webhook antes de disparar a requisição novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateWebhookByToken(context.Background(), discord.UpdateWebhookByTokenParams{
	WebhookID:    "123456789012345678",
	WebhookToken: "token_webhook_exemplo",
	Name:         "Monitoramento Exemplo",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.UpdateWebhookMessage

Edita uma mensagem específica já publicada por um webhook, substituindo texto, cartões incorporados, componentes interativos, anexos ou regras de menção. Todos os membros com acesso ao canal ou tópico passam a ver a mensagem corrigida no lugar da anterior.

**Quando usar:** Para atualizar o andamento de um incidente ou corrigir números em um aviso já publicado por webhook sem gerar uma mensagem duplicada no canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *BotClient) UpdateWebhookMessage(ctx context.Context, in UpdateWebhookMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Flags` | `*int64` | Não | Bitfield inteiro com sinalizações da mensagem. |
| `in.Embeds` | `[]json.RawMessage` | Não | Até 10 objetos embed que substituem os anteriores. |
| `in.Content` | `string` | Não | Texto revisado da mensagem, até 2000 caracteres. |
| `in.ThreadID` | `string` | Não | Identificador da thread onde a mensagem se encontra, se houver. |
| `in.Components` | `[]json.RawMessage` | Não | Novos componentes interativos que substituem os atuais. |
| `in.MessageID` | `string` | Sim | Identificador da mensagem do webhook que será editada. |
| `in.WebhookID` | `string` | Sim | Identificador único do webhook. |
| `in.Attachments` | `[]json.RawMessage` | Não | Lista de anexos mantidos ou atualizados. |
| `in.WebhookToken` | `string` | Sim | Token secreto do webhook. |
| `in.AllowedMentions` | `json.RawMessage` | Não | Configuração JSON que define quais menções disparam avisos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a mensagem editada em JSON (com o segredo do webhook ocultado), o identificador de log no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A mensagem indicada não pertence ao webhook, o token é inválido ou o novo conteúdo ultrapassa os limites aceitos pelo Discord.
- `composio.ErrWriteResponseUnreadable`: A edição não é repetida automaticamente e o corpo da resposta voltou ilegível. Confira a mensagem no canal antes de reenviar.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
res, _, err := botClient.UpdateWebhookMessage(context.Background(), discord.UpdateWebhookMessageParams{
	WebhookID:    "123456789012345678",
	WebhookToken: "token_webhook_exemplo",
	MessageID:    "456789012345678901",
	Content:      "Incidente resolvido às 14h30.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### BotClient.Version

Informa a versão do conjunto de ferramentas de bot do Discord no Composio que está fixada na instância atual do cliente.

**Quando usar:** Para registrar em logs de inicialização ou conferir em tempo de execução qual versão fixa da integração de bot está sendo enviada nas chamadas.

**Rota da API:** Lê a versão configurada em memória no cliente, sem chamada de rede.

```go
func (c *BotClient) Version() string
```

**Retorno:** `string`. Devolve o texto da versão ativa configurada no cliente de bot.

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
botClient, err := discord.NewBotClientFromEnv()
if err != nil {
	return err
}
fmt.Println(botClient.Version())
```

