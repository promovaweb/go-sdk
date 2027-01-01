# UserClient (Discord (Composio) SDK para Go)

Executa ações do Discord em nome da conta conectada do usuário pelo Composio, como consulta de perfil, servidores e conexões.

### UserClient.ConsumeEntitlement

Marca um benefício ou item consumível de uma aplicação do Discord como utilizado, encerrando o saldo daquele direito de forma permanente e irreversível. Ação marcada como obsoleta na documentação do Composio; prefira a ação substituta quando disponível.

**Quando usar:** Após entregar ao usuário um recurso adquirido dentro de um aplicativo integrado ao Discord e precisar dar baixa definitiva no item em fluxos legados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) ConsumeEntitlement(ctx context.Context, in UserConsumeEntitlementParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ApplicationID` | `string` | Sim | Identificador da aplicação proprietária do direito de uso. |
| `in.EntitlementID` | `string` | Sim | Identificador do direito de uso que será marcado como consumido. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação do consumo em JSON, o identificador de execução no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A aplicação ou o direito não foi encontrado, o item já foi consumido antes ou a conta conectada não tem permissão para essa operação.
- `composio.ErrWriteResponseUnreadable`: O consumo não pode ser desfeito e não é repetido automaticamente. Liste os direitos do usuário antes de tentar baixar o mesmo item outra vez.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.ConsumeEntitlement(context.Background(), discord.UserConsumeEntitlementParams{
	ApplicationID: "123456789012345678",
	EntitlementID: "234567890123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.DeleteTestEntitlement

Exclui permanentemente um direito de teste vinculado a uma aplicação no Discord, revogando de imediato o acesso simulado sem possibilidade de recuperação. Ação marcada como obsoleta na documentação do Composio; use a alternativa atual quando disponível.

**Quando usar:** No encerramento de testes de assinatura ou compra em aplicativos integrados, para remover concessões fictícias criadas em ambiente de homologação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) DeleteTestEntitlement(ctx context.Context, in UserDeleteTestEntitlementParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ApplicationID` | `string` | Sim | Identificador da aplicação dona do direito de uso de teste. |
| `in.EntitlementID` | `string` | Sim | Identificador do direito de uso de teste a remover. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a confirmação da exclusão em JSON, o identificador de log no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O direito de teste não existe, pertence a uma compra real que não pode ser apagada por esta rota ou a conta não tem permissão.
- `composio.ErrWriteResponseUnreadable`: A remoção definitiva não tem nova tentativa automática e a resposta voltou ilegível. Consulte a lista de direitos antes de repetir a exclusão.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.DeleteTestEntitlement(context.Background(), discord.UserDeleteTestEntitlementParams{
	ApplicationID: "123456789012345678",
	EntitlementID: "234567890123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.DeleteUserApplicationRoleConnection

Apaga permanentemente o vínculo de cargo conectado de uma aplicação para o usuário autenticado, limpando os metadados exibidos no perfil e removendo a elegibilidade para cargos vinculados nos servidores que dependem dessa integração.

**Quando usar:** Quando o usuário decide desvincular sua conta externa de uma aplicação no Discord ou encerrar o compartilhamento de metadados usados para cargos vinculados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) DeleteUserApplicationRoleConnection(ctx context.Context, in UserDeleteUserApplicationRoleConnectionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ApplicationID` | `string` | Sim | Identificador da aplicação cuja conexão de cargo será apagada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado confirmando a exclusão do vínculo com o identificador de log no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A aplicação informada é inválida ou a autenticação OAuth2 do usuário não inclui o escopo necessário para gerenciar vínculos de cargo.
- `composio.ErrWriteResponseUnreadable`: A desconexão não pode ser desfeita e o retorno chegou ilegível. Confira o perfil do usuário antes de enviar a remoção novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.DeleteUserApplicationRoleConnection(context.Background(), discord.UserDeleteUserApplicationRoleConnectionParams{
	ApplicationID: "123456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.EditApplicationCommandPermissions

Substitui a lista de permissões de um comando de aplicação em um servidor específico, definindo quais cargos, canais ou membros podem acioná-lo. As novas regras entram em vigor imediatamente para quem tenta usar o comando no servidor.

**Quando usar:** Para liberar um comando administrativo apenas para cargos da moderação ou restringir comandos de suporte a canais específicos do servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) EditApplicationCommandPermissions(ctx context.Context, in UserEditApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor onde as permissões serão aplicadas. |
| `in.CommandID` | `string` | Sim | Identificador snowflake do comando de aplicação. |
| `in.Permissions` | `[]json.RawMessage` | Sim | Lista JSON de regras de permissão aplicadas ao comando no servidor. |
| `in.ApplicationID` | `string` | Sim | Identificador snowflake da aplicação proprietária do comando. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o conjunto atualizado de regras de permissão do comando em JSON, o identificador de execução no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O servidor, a aplicação ou o comando não existe, a lista de permissões está malformada ou o usuário não tem permissão para configurar comandos no servidor.
- `composio.ErrWriteResponseUnreadable`: A gravação das permissões retornou resposta ilegível sem repetição automática. Consulte as permissões atuais do comando antes de reenviar.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.EditApplicationCommandPermissions(context.Background(), discord.UserEditApplicationCommandPermissionsParams{
	ApplicationID: "123456789012345678",
	GuildID:       "234567890123456789",
	CommandID:     "345678901234567890",
	Permissions: []json.RawMessage{
		json.RawMessage(`{"id":"456789012345678901","type":1,"permission":true}`),
	},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.GetApplicationCommandPermissions

Consulta as regras de permissão configuradas para um comando específico de uma aplicação dentro de um servidor, exibindo quais cargos, canais ou membros estão autorizados ou bloqueados.

**Quando usar:** Antes de alterar regras de acesso de um comando ou ao investigar por que determinado cargo não consegue acionar um comando de barra em um canal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetApplicationCommandPermissions(ctx context.Context, in UserGetApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor alvo. |
| `in.CommandID` | `string` | Sim | Identificador snowflake do comando consultado. |
| `in.ApplicationID` | `string` | Sim | Identificador snowflake da aplicação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve as permissões configuradas para o comando em JSON, o identificador de log no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O comando não possui sobrescritas configuradas, algum identificador é inválido ou o usuário não tem acesso às configurações do servidor.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.GetApplicationCommandPermissions(context.Background(), discord.UserGetApplicationCommandPermissionsParams{
	ApplicationID: "123456789012345678",
	GuildID:       "234567890123456789",
	CommandID:     "345678901234567890",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### UserClient.GetBatchApplicationCommandPermissions

Busca de uma só vez as regras de permissão de todos os comandos de uma aplicação dentro de um servidor, sem alterar nenhuma configuração existente.

**Quando usar:** Para auditar em lote quais cargos e canais podem executar os comandos de um bot ou preencher uma tela administrativa com o mapa de acessos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetBatchApplicationCommandPermissions(ctx context.Context, in UserGetBatchApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador do servidor onde os comandos estão configurados. |
| `in.ApplicationID` | `string` | Sim | Identificador da aplicação consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a lista de permissões de todos os comandos da aplicação no servidor em JSON, o identificador de log no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O servidor ou a aplicação não foi encontrado ou a conta autenticada não tem permissão para ler as regras de comandos.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.GetBatchApplicationCommandPermissions(context.Background(), discord.UserGetBatchApplicationCommandPermissionsParams{
	ApplicationID: "123456789012345678",
	GuildID:       "234567890123456789",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### UserClient.GetCurrentUserApplicationEntitlements

Lista os direitos de compra e assinaturas do usuário autenticado em uma aplicação do Discord, aceitando filtros por servidor, itens específicos, paginação e omissão de registros encerrados ou excluídos.

**Quando usar:** Ao abrir um painel ou recurso pago ligado ao Discord e confirmar se o usuário conectado possui assinatura ativa ou benefício liberado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetCurrentUserApplicationEntitlements(ctx context.Context, in UserGetCurrentUserApplicationEntitlementsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.After` | `string` | Não | Retorna apenas registros posteriores a este identificador snowflake. |
| `in.Limit` | `*int64` | Não | Quantidade máxima de itens retornados, entre 1 e 100, padrão 100. |
| `in.Before` | `string` | Não | Retorna apenas registros anteriores a este identificador snowflake. |
| `in.SkuIDs` | `[]string` | Não | Lista opcional de identificadores de SKU para restringir o resultado. |
| `in.GuildID` | `string` | Não | Filtra pelos direitos de uso concedidos para este servidor. |
| `in.ExcludeEnded` | `*bool` | Não | Omite direitos de uso encerrados quando marcado como verdadeiro. |
| `in.ApplicationID` | `string` | Sim | Identificador da aplicação cujos direitos de uso serão listados. |
| `in.ExcludeDeleted` | `*bool` | Não | Omite direitos de uso já excluídos quando marcado como verdadeiro. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a lista de direitos encontrados em JSON, o identificador de execução no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A aplicação não existe, o limite ou cursores de paginação são inválidos ou a conexão OAuth2 não tem escopo para consultar direitos.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
limit := int64(25)
res, _, err := userClient.GetCurrentUserApplicationEntitlements(context.Background(), discord.UserGetCurrentUserApplicationEntitlementsParams{
	ApplicationID: "123456789012345678",
	Limit:         &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### UserClient.GetGateway

Consulta o endereço WebSocket oficial do gateway do Discord informado pela API, sem abrir conexão em tempo real nem alterar recursos da conta.

**Quando usar:** Ao checar se a API do Discord está acessível ou descobrir dinamicamente a URL atual do gateway antes de iniciar uma conexão em tempo real.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetGateway(ctx context.Context, in UserGetGatewayParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `UserGetGatewayParams` | Sim | Estrutura de entrada vazia exigida pela assinatura da chamada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o objeto JSON com a URL do gateway do Discord, o identificador de log no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Discord está temporariamente indisponível ou a conexão autenticada no Composio recusou a requisição.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.GetGateway(context.Background(), discord.UserGetGatewayParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### UserClient.GetGuildTemplate

Recupera os detalhes de um modelo de servidor do Discord a partir do código informado, incluindo a estrutura de canais, cargos e ajustes salvos no modelo.

**Quando usar:** Para inspecionar a organização de canais e cargos de um modelo de comunidade antes de reutilizá-lo ou documentar o padrão adotado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetGuildTemplate(ctx context.Context, in UserGetGuildTemplateParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Code` | `string` | Sim | Código único que identifica o modelo de servidor a consultar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve a definição completa do modelo de servidor em JSON, o identificador de execução no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O código de modelo não existe, foi revogado pelo servidor de origem ou está fora do formato aceito.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.GetGuildTemplate(context.Background(), discord.UserGetGuildTemplateParams{
	Code: "hgM48Av5Q69A",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### UserClient.GetGuildWidget

Consulta os dados públicos do widget de um servidor do Discord, trazendo o nome do servidor, o link de convite instantâneo quando habilitado, os canais de voz expostos e os membros online visíveis.

**Quando usar:** Para mostrar em um site ou portal externo quantos membros estão online na comunidade e listar os canais públicos configurados no widget.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetGuildWidget(ctx context.Context, in UserGetGuildWidgetParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor consultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o JSON público do widget do servidor, o identificador de log no Composio, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O servidor não foi encontrado ou o recurso de widget está desativado nas configurações do servidor.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.GetGuildWidget(context.Background(), discord.UserGetGuildWidgetParams{
	GuildID: "123456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID, string(res.Data))
```

### UserClient.GetGuildWidgetPNG

Obtém a imagem PNG do selo de widget de um servidor do Discord no estilo visual escolhido, pronta para exibição em páginas públicas ou documentação.

**Quando usar:** Para incorporar um badge visual atualizado com o status online do servidor em páginas institucionais, portais ou arquivos de apresentação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetGuildWidgetPNG(ctx context.Context, in UserGetGuildWidgetPNGParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Style` | `string` | Não | Estilo visual escolhido para o banner PNG do widget. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Devolve o resultado retornado pelo Composio com os dados da imagem do widget, o identificador de log, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O servidor não existe, o widget está desabilitado nas configurações do servidor ou o estilo visual pedido não é suportado.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.GetGuildWidgetPNG(context.Background(), discord.UserGetGuildWidgetPNGParams{
	GuildID: "123456789012345678",
	Style:   "shield",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.GetInvite

Consulta os detalhes de um convite do Discord pelo código informado usando a ação antiga, marcada como descontinuada.

**Quando usar:** Mantida apenas para compatibilidade com integrações que ainda dependem da ação legada de leitura de convites; em fluxos novos, prefira a resolução atual de convites.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetInvite(ctx context.Context, in UserGetInviteParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.InviteCode` | `string` | Sim | Código do convite do Discord, como 0vCdhLbwjZZTWZLD. |
| `in.WithCounts` | `*bool` | Não | Inclui contagens aproximadas de membros e de usuários online. |
| `in.WithExpiration` | `*bool` | Não | Inclui a data de expiração do convite na resposta. |
| `in.GuildScheduledEventID` | `string` | Não | Identificador de um evento agendado do servidor a incluir na resposta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado bruto da execução com os dados do convite, a resposta HTTP do Composio e o erro caso a validação ou a chamada falhe.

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
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
withCounts := true
withExpiration := true
res, _, err := userClient.GetInvite(ctx, discord.UserGetInviteParams{
	InviteCode:     "equipe-exemplo",
	WithCounts:     &withCounts,
	WithExpiration: &withExpiration,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.GetMyGuildMember

Busca os dados de associação da conta autenticada em um servidor específico do Discord.

**Quando usar:** Ideal para verificar apelido, cargos atribuídos e data de entrada do próprio usuário conectado dentro de um servidor.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetMyGuildMember(ctx context.Context, in UserGetMyGuildMemberParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor onde o perfil de membro será buscado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução contendo o registro do membro no servidor, os metadados da resposta HTTP e o erro eventual.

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
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.GetMyGuildMember(ctx, discord.UserGetMyGuildMemberParams{
	GuildID: "123456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.GetMyOAuth2Authorization

Obtém os detalhes da autorização OAuth2 ativa para o usuário conectado no Discord.

**Quando usar:** Ajuda a conferir quais escopos foram concedidos, qual aplicação emitiu o token e quando a autorização atual expira.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetMyOAuth2Authorization(ctx context.Context, in UserGetMyOAuth2AuthorizationParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `UserGetMyOAuth2AuthorizationParams` | Sim | Estrutura vazia de parâmetros da consulta; nenhum campo adicional é exigido para ler a autorização atual. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados retornados pela ferramenta sobre a autorização ativa, a resposta HTTP recebida e o erro se a chamada não concluir.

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
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.GetMyOAuth2Authorization(ctx, discord.UserGetMyOAuth2AuthorizationParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.GetMyUser

Recupera o perfil da conta de usuário autenticada via OAuth2 no Discord.

**Quando usar:** Serve para identificar o nome, identificador, avatar e demais informações básicas de quem autorizou a conexão.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetMyUser(ctx context.Context, in UserGetMyUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `UserGetMyUserParams` | Sim | Estrutura vazia de entrada, pois a consulta atua sempre sobre a conta vinculada ao token atual. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado bruto com os atributos do perfil autenticado, a resposta HTTP do Composio e um erro em caso de falha.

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
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.GetMyUser(ctx, discord.UserGetMyUserParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.GetOpenIDConnectUserInfo

Consulta as declarações de identidade do usuário autenticado no formato OpenID Connect.

**Quando usar:** Recomendado em fluxos de login federado que precisam ler os atributos padronizados de identidade fornecidos pelo Discord.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetOpenIDConnectUserInfo(ctx context.Context, in UserGetOpenIDConnectUserInfoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `UserGetOpenIDConnectUserInfoParams` | Sim | Estrutura vazia de parâmetros, sem campos de filtro ou seleção. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com as declarações OpenID Connect, os metadados da resposta HTTP e o erro eventual.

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
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.GetOpenIDConnectUserInfo(ctx, discord.UserGetOpenIDConnectUserInfoParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.GetPublicKeys

Obtém o conjunto de chaves públicas publicado pelo Discord para verificação criptográfica.

**Quando usar:** Necessário quando sua aplicação valida assinaturas de tokens ou cargas enviadas pelo Discord sem manter chaves fixas no código.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetPublicKeys(ctx context.Context, in UserGetPublicKeysParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `UserGetPublicKeysParams` | Sim | Estrutura vazia de entrada para disparar a consulta das chaves públicas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado contendo as chaves públicas devolvidas pela plataforma, a resposta HTTP do Composio e um erro se houver falha.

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
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.GetPublicKeys(ctx, discord.UserGetPublicKeysParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.GetSKUSubscription

Busca uma assinatura específica vinculada a um item de venda de aplicação no Discord.

**Quando usar:** Útil para consultar o estado, o período vigente e o titular de uma assinatura individual já identificada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetSKUSubscription(ctx context.Context, in UserGetSKUSubscriptionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.SkuID` | `string` | Sim | Identificador do SKU ao qual a assinatura pertence. |
| `in.SubscriptionID` | `string` | Sim | Identificador da assinatura a ser recuperada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Os dados da assinatura encontrados na execução, a resposta HTTP da chamada e o erro caso falte algum identificador ou a API recuse o pedido.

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
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.GetSKUSubscription(ctx, discord.UserGetSKUSubscriptionParams{
	SkuID:          "223456789012345678",
	SubscriptionID: "323456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.GetUser

Consulta os dados públicos de um usuário do Discord a partir do identificador numérico.

**Quando usar:** Indicado para resolver nome de exibição, identificador global e avatar de outro participante conhecido pelo identificador.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetUser(ctx context.Context, in UserGetUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.UserID` | `string` | Sim | Identificador do usuário que será consultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com o objeto do usuário, os metadados HTTP do Composio e o erro se a consulta falhar.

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
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.GetUser(ctx, discord.UserGetUserParams{
	UserID: "423456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.GetUserApplicationRoleConnection

Lê a conexão de cargo vinculado do usuário autenticado para uma aplicação do Discord.

**Quando usar:** Apropriado para conferir o nome de plataforma e os metadados já sincronizados antes de atualizar ou remover o vínculo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) GetUserApplicationRoleConnection(ctx context.Context, in UserGetUserApplicationRoleConnectionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.ApplicationID` | `string` | Sim | Identificador snowflake da aplicação consultada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado bruto com os metadados da conexão de cargo, a resposta HTTP da chamada e eventual erro.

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
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.GetUserApplicationRoleConnection(ctx, discord.UserGetUserApplicationRoleConnectionParams{
	ApplicationID: "523456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.InviteResolve

Resolve um código ou link de convite do Discord para obter os dados do servidor e do canal de destino.

**Quando usar:** Preferido sempre que você precisa inspecionar um convite antes de exibi-lo ou validá-lo, incluindo contagens aproximadas e data de expiração.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) InviteResolve(ctx context.Context, in UserInviteResolveParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Code` | `string` | Sim | Código, slug personalizado ou URL completa do convite a resolver. |
| `in.WithCounts` | `*bool` | Não | Adiciona estimativas de total de membros e de presenças online. |
| `in.WithExpiration` | `*bool` | Não | Inclui o prazo de validade do convite no retorno. |
| `in.GuildScheduledEventID` | `string` | Não | Identificador de evento agendado do servidor retornado junto ao convite. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com os detalhes do convite resolvido, a resposta HTTP recebida e o erro se o código estiver vazio ou inválido.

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
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
withCounts := true
withExpiration := true
res, _, err := userClient.InviteResolve(ctx, discord.UserInviteResolveParams{
	Code:           "comunidade-exemplo",
	WithCounts:     &withCounts,
	WithExpiration: &withExpiration,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.LeaveGuild

Remove a conta de usuário autenticada de um servidor do Discord usando a ação antiga, marcada como descontinuada.

**Quando usar:** Apenas para manter fluxos legados que desligam a conta de um servidor; em integrações novas, prefira a saída de servidor pelo cliente de bot. A operação não pode ser desfeita e não tem repetição automática.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) LeaveGuild(ctx context.Context, in UserLeaveGuildParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.GuildID` | `string` | Sim | Identificador snowflake do servidor que será deixado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução devolvido pelo Composio, os metadados da resposta HTTP e o erro em caso de recusa ou falha de leitura.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A saída do servidor pode ter sido concluída sem resposta legível. Liste os servidores da conta antes de repetir a chamada.
- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.LeaveGuild(ctx, discord.UserLeaveGuildParams{
	GuildID: "123456789012345678",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.ListGuilds

Percorre automaticamente as páginas de servidores dos quais o usuário autenticado participa.

**Quando usar:** Escolha este atalho quando quiser receber os servidores já convertidos em uma lista tipada, com controle de limite de páginas, quantidade máxima e detecção de cursor repetido.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) ListGuilds(ctx context.Context, req ListGuildsRequest) (GuildListResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Before` | `string` | Não | Busca apenas servidores com snowflake menor que este valor; não pode ser combinado com o filtro posterior. |
| `req.After` | `string` | Não | Busca apenas servidores com snowflake maior que este valor; não pode ser combinado com o filtro anterior. |
| `req.PageSize` | `int` | Não | Quantidade de servidores solicitada por página, entre 1 e 200, com padrão 200. |
| `req.WithCounts` | `bool` | Não | Solicita a contagem aproximada de membros e usuários presentes em cada servidor. |
| `req.MaxPages` | `int` | Não | Teto de chamadas feitas à API durante a paginação, com padrão 10 e mínimo 0. |
| `req.MaxGuilds` | `int` | Não | Limite total de servidores acumulados no retorno, sendo 0 sem limite. |

**Retorno:** `(GuildListResult, error)`. Um resumo paginado com a lista de servidores, total de páginas lidas, indicador de truncamento, identificadores de log e cargas brutas, além do erro caso alguma etapa falhe.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Guilds` | `[]Guild` | Lista de servidores recuperados nas páginas consultadas. |
| `PagesRead` | `int` | Quantidade de páginas consultadas na API durante a listagem. |
| `Truncated` | `bool` | Indica se ainda podem existir mais páginas ou se o limite máximo de servidores interrompeu a leitura. |
| `LogIDs` | `[]string` | Identificadores de log de execução do Composio para cada página lida. |
| `Raws` | `[]json.RawMessage` | Corpos JSON originais devolvidos em cada página da chamada. |

**Erros para tratar:**

- `ErrRepeatedCursor`: O Discord devolveu um cursor de paginação já visitado nesta leitura. Interrompa o laço e inspecione os servidores acumulados.
- `ErrUnrecognizedResponse`: A página retornada veio em um formato inesperado ou com identificador de servidor inválido. Leia as cargas brutas no resultado para diagnóstico.
- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
list, err := userClient.ListGuilds(ctx, discord.ListGuildsRequest{
	PageSize:   50,
	WithCounts: true,
	MaxPages:   3,
	MaxGuilds:  100,
})
if err != nil {
	return err
}
fmt.Println(len(list.Guilds), list.Truncated)
```

### UserClient.ListMyConnections

Lista as contas de terceiros vinculadas ao perfil do usuário autenticado no Discord.

**Quando usar:** Ajuda a exibir ou verificar serviços externos integrados ao perfil, como plataformas de código, streaming ou jogos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) ListMyConnections(ctx context.Context, in UserListMyConnectionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `UserListMyConnectionsParams` | Sim | Estrutura vazia de parâmetros para listar todas as conexões associadas à conta autenticada. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com a lista de conexões externas do usuário, a resposta HTTP do Composio e o erro eventual.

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
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.ListMyConnections(ctx, discord.UserListMyConnectionsParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.ListMyGuilds

Busca uma única página de servidores nos quais o usuário autenticado está presente.

**Quando usar:** Adequado quando você prefere controlar manualmente os cursores de paginação ou ler diretamente a carga JSON bruta devolvida pelo Discord.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) ListMyGuilds(ctx context.Context, in UserListMyGuildsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.After` | `string` | Não | Busca servidores posicionados após este identificador. |
| `in.Limit` | `*int64` | Não | Máximo de servidores retornados, de 1 a 200, padrão 200. |
| `in.Before` | `string` | Não | Busca servidores posicionados antes deste identificador. |
| `in.WithCounts` | `*bool` | Não | Inclui contagens aproximadas de membros e usuários online em cada servidor. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado bruto contendo a página de servidores, os metadados HTTP da chamada e o erro caso a requisição falhe.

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
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
limit := int64(50)
withCounts := true
res, _, err := userClient.ListMyGuilds(ctx, discord.UserListMyGuildsParams{
	Limit:      &limit,
	WithCounts: &withCounts,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.ListSKUSubscriptions

Lista as assinaturas vinculadas a um item de venda específico no Discord.

**Quando usar:** Serve para auditar assinantes ativos, filtrar por usuário e paginar grandes volumes de assinaturas de uma aplicação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) ListSKUSubscriptions(ctx context.Context, in UserListSKUSubscriptionsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.After` | `string` | Não | Cursor para paginação adiante a partir deste identificador de assinatura. |
| `in.Limit` | `*int64` | Não | Limite de assinaturas retornadas, entre 1 e 100, padrão 100. |
| `in.Before` | `string` | Não | Cursor para paginação retroativa antes deste identificador de assinatura. |
| `in.SkuID` | `string` | Sim | Identificador do SKU cujas assinaturas serão listadas. |
| `in.UserID` | `string` | Não | Filtra as assinaturas pertencentes a este usuário. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado bruto com a página de assinaturas do item consultado, a resposta HTTP do Composio e o erro eventual.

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
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
limit := int64(25)
res, _, err := userClient.ListSKUSubscriptions(ctx, discord.UserListSKUSubscriptionsParams{
	SkuID:  "223456789012345678",
	UserID: "423456789012345678",
	Limit:  &limit,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.ListStickerPacks

Consulta o catálogo de pacotes de figurinhas padrão disponíveis no Discord.

**Quando usar:** Útil para montar seletores de figurinhas ou mapear identificadores oficiais oferecidos pela plataforma.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) ListStickerPacks(ctx context.Context, in UserListStickerPacksParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in` | `UserListStickerPacksParams` | Sim | Estrutura vazia de entrada; a listagem retorna todos os pacotes padrão disponíveis. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado da execução com os pacotes de figurinhas, os metadados da resposta HTTP e um erro em caso de falha.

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
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.ListStickerPacks(ctx, discord.UserListStickerPacksParams{})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.ModifyCurrentUser

Altera nome de usuário ou avatar da conta autenticada usando a ação antiga, marcada como descontinuada.

**Quando usar:** Restrito a integrações antigas que ainda atualizam o perfil por esta ação; para código novo, prefira a atualização de perfil disponível no cliente de bot. A escrita não é repetida automaticamente.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) ModifyCurrentUser(ctx context.Context, in UserModifyCurrentUserParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Avatar` | `string` | Não | Novo avatar enviado como data URI de imagem em Base64. |
| `in.Username` | `string` | Não | Novo nome de usuário da conta. |
| `in.RemoveAvatar` | `*bool` | Não | Quando verdadeiro, remove o avatar atual enviando nulo para a API do Discord. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado bruto com o perfil atualizado, a resposta HTTP do Composio e o erro se a gravação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: A alteração de perfil pode ter sido salva sem retorno legível. Consulte o perfil atual antes de enviar o ajuste novamente.
- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.ModifyCurrentUser(ctx, discord.UserModifyCurrentUserParams{
	Username: "mariana_exemplo",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.UpdateUserApplicationRoleConnection

Atualiza o nome de plataforma, o identificador externo e os metadados da conexão de cargo vinculado do usuário.

**Quando usar:** Indicado após sincronizar níveis, selos ou conquistas do seu sistema para que o Discord avalie os requisitos de cargos vinculados. A gravação não tem repetição automática.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *UserClient) UpdateUserApplicationRoleConnection(ctx context.Context, in UserUpdateUserApplicationRoleConnectionParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `in.Metadata` | `json.RawMessage` | Não | Objeto JSON que mapeia chaves de metadados da conexão de cargo para valores em texto. |
| `in.PlatformName` | `string` | Não | Nome de exibição da plataforma externa conectada, até 50 caracteres. |
| `in.ApplicationID` | `string` | Sim | Identificador snowflake da aplicação vinculada. |
| `in.PlatformUsername` | `string` | Não | Nome de usuário na plataforma externa conectada, até 100 caracteres. |

**Retorno:** `(ToolResult, *composio.Response, error)`. O resultado bruto com a conexão de cargo atualizada, a resposta HTTP da chamada e o erro caso falte o identificador da aplicação ou ocorra recusa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador de log da execução no Composio. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela execução da ferramenta. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão em JSON bruto retornados junto da resposta, quando presentes. |

**Erros para tratar:**

- `composio.ErrWriteResponseUnreadable`: Os metadados da conexão de cargo podem ter sido gravados sem confirmação legível. Leia a conexão atual antes de reenviar.
- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
res, _, err := userClient.UpdateUserApplicationRoleConnection(ctx, discord.UserUpdateUserApplicationRoleConnectionParams{
	ApplicationID:    "523456789012345678",
	PlatformName:     "Academia Exemplo",
	PlatformUsername: "mariana.silva",
	Metadata:         json.RawMessage(`{"nivel":"3"}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### UserClient.Version

Informa a versão do conjunto de ferramentas de usuário do Discord configurada neste cliente.

**Quando usar:** Prático para registrar em logs, diagnósticos ou verificações de ambiente qual versão fixada está sendo enviada ao Composio.

**Rota da API:** Lê a versão configurada em memória no cliente, sem chamada de rede.

```go
func (c *UserClient) Version() string
```

**Retorno:** `string`. O texto com a versão ativa configurada no cliente de usuário.

**Erros para tratar:**

- `ErrProviderAPI`: O Discord recusou a operação (como permissão ausente do bot, canal inexistente ou cargo acima da hierarquia). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do Discord não está autorizada. Verifique a chave configurada e a conexão do bot ou do usuário no Composio.
- `composio.ErrRateLimited`: Limite de requisições do Discord ou do Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de fazer nova tentativa.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal ou servidor no Discord antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no Discord antes de repetir operações de envio ou moderação.

**Exemplo:**

```go
userClient, err := discord.NewUserClientFromEnv()
if err != nil {
	return err
}
fmt.Println(userClient.Version())
```

