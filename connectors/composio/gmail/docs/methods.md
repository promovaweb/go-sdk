# Referência de métodos do Gmail (Composio) SDK para Go

SDK da Promovaweb para você integrar o Gmail pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](#client)
  - [`Client.BatchDeleteMessages`](#clientbatchdeletemessages): Exclui permanentemente várias mensagens do Gmail de uma só vez sem enviá-las para a lixeira. A ação não pode ser desfeita e nunca é repetida automaticamente.
  - [`Client.BatchModifyMessages`](#clientbatchmodifymessages): Adiciona ou remove marcadores em várias mensagens simultaneamente em uma única chamada.
  - [`Client.ComposeDraft`](#clientcomposedraft): Valida cabeçalhos e anexos, envia os arquivos ao armazenamento da Composio e grava um rascunho no Gmail retornando os IDs já interpretados.
  - [`Client.CreateDraft`](#clientcreatedraft): Cria um novo rascunho na caixa do Gmail passando os parâmetros diretos da ferramenta.
  - [`Client.CreateFilter`](#clientcreatefilter): Cria uma regra automática de filtro na conta do Gmail, alterando como futuras mensagens recebidas serão classificadas ou encaminhadas.
  - [`Client.CreateLabel`](#clientcreatelabel): Cria um novo marcador personalizado na conta do Gmail com nome, cores e visibilidade opcionais.
  - [`Client.DeleteDraft`](#clientdeletedraft): Apaga permanentemente um rascunho salvo no Gmail. A exclusão não pode ser revertida e não é repetida automaticamente.
  - [`Client.DeleteFilter`](#clientdeletefilter): Remove permanentemente uma regra de filtro configurada na conta do Gmail. A exclusão não pode ser desfeita.
  - [`Client.DeleteLabel`](#clientdeletelabel): Exclui permanentemente um marcador criado pelo usuário na conta do Gmail. Não remove as mensagens, mas a remoção do marcador é irreversível.
  - [`Client.DeleteMessage`](#clientdeletemessage): Apaga permanentemente uma única mensagem do Gmail sem passá-la pela lixeira. Operação irreversível e sem retentativa automática.
  - [`Client.DeleteThread`](#clientdeletethread): Exclui permanentemente toda uma conversa e todas as mensagens contidas nela, sem enviá-las à lixeira. Não pode ser desfeita.
  - [`Client.DownloadAttachment`](#clientdownloadattachment): Baixa um anexo de e-mail, higieniza o nome do arquivo e decodifica automaticamente os bytes inline ou devolve a referência de arquivo retornada pela Composio.
  - [`Client.FetchEmails`](#clientfetchemails): Pesquisa e recupera e-mails da caixa postal usando a sintaxe de busca do Gmail, marcadores e opções de detalhamento.
  - [`Client.ForwardMessage`](#clientforwardmessage): Encaminha uma mensagem existente do Gmail para novos destinatários finais, com texto adicional opcional. O envio não pode ser desfeito e nunca é repetido automaticamente.
  - [`Client.GetAttachment`](#clientgetattachment): Solicita à ferramenta do Gmail na Composio o conteúdo bruto ou a referência de arquivo de um anexo específico.
  - [`Client.GetAutoForwarding`](#clientgetautoforwarding): Consulta se o encaminhamento automático está ativo na conta e qual destino e ação estão configurados.
  - [`Client.GetContacts`](#clientgetcontacts): Lista contatos salvos na conta Google vinculada, podendo incluir contatos sugeridos com quem houve troca de mensagens.
  - [`Client.GetDraft`](#clientgetdraft): Recupera os detalhes completos, cabeçalhos ou payload bruto de um rascunho pelo identificador.
  - [`Client.GetFilter`](#clientgetfilter): Consulta os critérios e as ações configuradas em um filtro específico do Gmail.
  - [`Client.GetIMAPSettings`](#clientgetimapsettings): Lê as configurações atuais de acesso IMAP da conta Gmail, incluindo estado ativo e regra de exclusão.
  - [`Client.GetLabel`](#clientgetlabel): Obtém nome, visibilidade, cores e contadores de mensagens e conversas de um marcador específico.
  - [`Client.GetLanguageSettings`](#clientgetlanguagesettings): Consulta a tag de idioma de exibição configurada atualmente na interface do Gmail.
  - [`Client.GetMessage`](#clientgetmessage): Busca uma mensagem específica do Gmail pelo identificador, no nível de detalhe escolhido.
  - [`Client.GetPOPSettings`](#clientgetpopsettings): Recupera as configurações atuais de acesso via protocolo POP da conta Gmail.
  - [`Client.GetPeople`](#clientgetpeople): Obtém os dados de um perfil específico no Google Contatos ou pagina a lista de outros contatos recentes.
  - [`Client.GetProfile`](#clientgetprofile): Retorna o endereço de e-mail, o último historyId e os totais de mensagens e conversas da caixa postal.
  - [`Client.GetSendAs`](#clientgetsendas): Consulta os detalhes de um endereço alternativo de envio (send-as) configurado na conta.
  - [`Client.GetThread`](#clientgetthread): Busca uma conversa completa do Gmail pelo identificador, trazendo todas as mensagens encadeadas.
  - [`Client.GetVacationSettings`](#clientgetvacationsettings): Consulta se a resposta automática de férias está habilitada e lê assunto, mensagem e período configurados.
  - [`Client.ImportMessage`](#clientimportmessage): Importa uma mensagem RFC 2822 codificada em base64url para a caixa postal, passando pelos filtros e pela classificação de spam do Gmail.
  - [`Client.InsertMessage`](#clientinsertmessage): Grava diretamente uma mensagem RFC 2822 na caixa postal sem executar filtros nem verificação de spam.
  - [`Client.ListCSEIdentities`](#clientlistcseidentities): Lista as identidades configuradas para criptografia do lado do cliente (CSE) na conta Google Workspace.
  - [`Client.ListCSEKeypairs`](#clientlistcsekeypairs): Lista os pares de chaves cadastrados para criptografia do lado do cliente (CSE) na caixa postal.
  - [`Client.ListDrafts`](#clientlistdrafts): Lista os rascunhos armazenados na conta do Gmail, com opção de trazer apenas IDs ou detalhes completos.
  - [`Client.ListFilters`](#clientlistfilters): Enumera todas as regras de filtro de e-mail configuradas atualmente na conta.
  - [`Client.ListForwardingAddresses`](#clientlistforwardingaddresses): Lista todos os endereços de destino cadastrados para encaminhamento automático na conta Gmail.
  - [`Client.ListHistory`](#clientlisthistory): Retorna os eventos incrementais ocorridos na caixa postal a partir de um StartHistoryID conhecido.
  - [`Client.ListLabels`](#clientlistlabels): Lista todos os marcadores do sistema e personalizados existentes na conta do Gmail.
  - [`Client.ListMessages`](#clientlistmessages): Lista mensagens do Gmail pela ferramenta legada GMAIL_LIST_MESSAGES, marcada como descontinuada no toolkit em favor de FetchEmails.
  - [`Client.ListSMIMEInfo`](#clientlistsmimeinfo): Lista as configurações e certificados S/MIME associados a um alias de envio específico.
  - [`Client.ListSendAs`](#clientlistsendas): Lista todos os endereços de envio (aliases) configurados na conta do Gmail.
  - [`Client.ListThreads`](#clientlistthreads): Lista conversas da caixa postal com filtro opcional na sintaxe de pesquisa do Gmail.
  - [`Client.ModifyMessageLabels`](#clientmodifymessagelabels): Adiciona ou remove marcadores de uma única mensagem no Gmail.
  - [`Client.ModifyThreadLabels`](#clientmodifythreadlabels): Adiciona ou remove marcadores em todas as mensagens de uma conversa do Gmail.
  - [`Client.MoveThreadToTrash`](#clientmovethreadtotrash): Move uma conversa inteira e todas as suas mensagens para a lixeira do Gmail.
  - [`Client.MoveToTrash`](#clientmovetotrash): Move uma única mensagem para a lixeira do Gmail de forma reversível até o esvaziamento.
  - [`Client.PatchLabel`](#clientpatchlabel): Atualiza parcialmente um marcador existente do Gmail, alterando apenas os campos enviados.
  - [`Client.PatchSendAs`](#clientpatchsendas): Modifica parcialmente as configurações de um endereço alternativo de envio (send-as) na conta do Gmail.
  - [`Client.RemoveLabel`](#clientremovelabel): Exclui permanentemente um marcador criado pelo usuário pela ferramenta legada GMAIL_REMOVE_LABEL (descontinuada). A ação é irreversível.
  - [`Client.ReplyThread`](#clientreplythread): Valida cabeçalhos e anexos, envia arquivos ao armazenamento da Composio e dispara uma resposta ao destinatário final em uma conversa existente. O envio não pode ser desfeito e nunca é repetido automaticamente.
  - [`Client.ReplyToThread`](#clientreplytothread): Envia diretamente uma resposta ao destinatário final dentro de uma conversa existente no Gmail. Não pode ser desfeita e nunca é repetida automaticamente.
  - [`Client.SearchMessages`](#clientsearchmessages): Pesquisa mensagens no Gmail e devolve uma lista tipada de resumos com remetente, assunto, trecho, marcadores e cursor de paginação.
  - [`Client.SearchPeople`](#clientsearchpeople): Pesquisa contatos salvos e opcionais outros contatos da conta Google por nome, e-mail, telefone ou empresa.
  - [`Client.SendDraft`](#clientsenddraft): Dispara imediatamente um rascunho salvo no Gmail para os destinatários finais configurados nele. O envio é irreversível e nunca é repetido automaticamente.
  - [`Client.SendEmail`](#clientsendemail): Envia diretamente um novo e-mail ao destinatário final pela conta Gmail conectada. A entrega não pode ser desfeita e nunca é repetida automaticamente.
  - [`Client.SendMessage`](#clientsendmessage): Valida destinatários, cabeçalhos e anexos, faz upload dos arquivos na Composio e envia um novo e-mail ao destinatário final. O envio não pode ser desfeito e nunca é repetido automaticamente.
  - [`Client.StopWatch`](#clientstopwatch): Interrompe as notificações push (watch) ativas configuradas na caixa postal do Gmail.
  - [`Client.UntrashMessage`](#clientuntrashmessage): Remove uma mensagem específica da lixeira do Gmail, devolvendo-a à caixa postal.
  - [`Client.UntrashThread`](#clientuntrashthread): Restaura uma conversa inteira e todas as suas mensagens que estavam na lixeira do Gmail.
  - [`Client.UpdateContact`](#clientupdatecontact): Atualiza os campos selecionados de um contato salvo no Google Contatos vinculado à conta.
  - [`Client.UpdateDraft`](#clientupdatedraft): Substitui assunto, corpo, destinatários ou anexos de um rascunho existente no Gmail.
  - [`Client.UpdateIMAPSettings`](#clientupdateimapsettings): Altera as configurações de acesso IMAP da conta Gmail, podendo habilitar, desabilitar ou mudar o comportamento de exclusão.
  - [`Client.UpdateLabel`](#clientupdatelabel): Atualiza nome, cores e visibilidade de um marcador existente na conta do Gmail.
  - [`Client.UpdateLanguageSettings`](#clientupdatelanguagesettings): Altera o idioma de exibição configurado na conta do Gmail.
  - [`Client.UpdatePOPSettings`](#clientupdatepopsettings): Modifica as configurações de acesso via protocolo POP da conta Gmail, alterando quais mensagens ficam disponíveis e o destino após o download.
  - [`Client.UpdateSendAs`](#clientupdatesendas): Atualiza as configurações de um alias de envio (send-as) da conta Gmail, como nome de exibição, assinatura e endereço de resposta.
  - [`Client.UpdateVacationSettings`](#clientupdatevacationsettings): Ativa, altera ou desliga a resposta automática de férias na conta do Gmail.
  - [`Client.Version`](#clientversion): Retorna a versão do toolkit do Gmail atualmente fixada nesta instância do cliente.
  - [`Client.WhoAmI`](#clientwhoami): Consulta a identidade da conta Gmail autenticada na conexão ativa da Composio.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Define o identificador padrão da conta conectada do Gmail na Composio enviado em todas as execuções do cliente.
  - [`WithUserID`](#withuserid): Define o identificador padrão do usuário final na Composio enviado em cada chamada do toolkit do Gmail.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada (DefaultVersion) do toolkit do Gmail usada nas execuções da Composio.
- [Funções auxiliares](#funções-auxiliares)
  - [`NewClient`](#newclient): Constrói um cliente tipado do Gmail a partir de um cliente base da Composio já inicializado.
  - [`NewClientFromEnv`](#newclientfromenv): Cria o cliente base da Composio e o cliente do Gmail lendo as variáveis de ambiente COMPOSIO_API_KEY e COMPOSIO_GMAIL_*.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Client

Cliente tipado que executa as 63 ferramentas do toolkit do Gmail na Composio e oferece 5 atalhos de alto nível para envio, resposta, busca, rascunho e download de anexos, seguro para uso concorrente.

### Client.BatchDeleteMessages

Exclui permanentemente várias mensagens do Gmail de uma só vez sem enviá-las para a lixeira. A ação não pode ser desfeita e nunca é repetida automaticamente.

**Quando usar:** Use em rotinas de limpeza definitiva em lote quando você já tem os IDs exatos das mensagens que podem sumir para sempre.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BatchDeleteMessages(ctx context.Context, in BatchDeleteMessagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da caixa postal ou 'me' para a conta autenticada. |
| `in.MessageIDs` | `[]string` | Sim | Lista obrigatória com os identificadores das mensagens que serão apagadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Resultado bruto da ferramenta (ToolResult), resposta HTTP da Composio e erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a exclusão em lote por permissão insuficiente, cota ou ID inválido. Verifique *ProviderError antes de repetir.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.BatchDeleteMessages(ctx, gmail.BatchDeleteMessagesParams{
	UserID:     "me",
	MessageIDs: []string{"18f1a2b3c4d5e601", "18f1a2b3c4d5e602"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.BatchModifyMessages

Adiciona ou remove marcadores em várias mensagens simultaneamente em uma única chamada.

**Quando usar:** Aplique ao arquivar, marcar como lido ou classificar dezenas de e-mails de uma vez sem iterar mensagem por mensagem.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) BatchModifyMessages(ctx context.Context, in BatchModifyMessagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Caixa postal alvo; omita ou use 'me' para a conta conectada. |
| `in.MessageIDs` | `[]string` | Sim | Lista obrigatória de identificadores das mensagens a alterar. |
| `in.AddLabelIDs` | `[]string` | Não | Identificadores dos marcadores que devem ser adicionados às mensagens. |
| `in.RemoveLabelIDs` | `[]string` | Não | Identificadores dos marcadores que devem ser removidos das mensagens. |

**Retorno:** `(ToolResult, *composio.Response, error)`. Envelope ToolResult com o retorno da Composio, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: O Gmail rejeitou algum identificador de mensagem ou marcador informado. Inspecione *ProviderError.Message e Code.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.BatchModifyMessages(ctx, gmail.BatchModifyMessagesParams{
	UserID:         "me",
	MessageIDs:     []string{"18f1a2b3c4d5e601", "18f1a2b3c4d5e602"},
	AddLabelIDs:    []string{"Label_10"},
	RemoveLabelIDs: []string{"UNREAD"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ComposeDraft

Valida cabeçalhos e anexos, envia os arquivos ao armazenamento da Composio e grava um rascunho no Gmail retornando os IDs já interpretados.

**Quando usar:** Prefira este atalho sempre que precisar montar um rascunho com ou sem anexos sem lidar manualmente com upload prévio nem JSON bruto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ComposeDraft(ctx context.Context, in ComposeDraftInput) (ComposeDraftResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.To` | `string` | Não | Endereço de e-mail do destinatário principal. |
| `in.ExtraRecipients` | `[]string` | Não | Destinatários principais adicionais; exige que o destinatário primário esteja preenchido. |
| `in.CC` | `[]string` | Não | Endereços em cópia visível. |
| `in.BCC` | `[]string` | Não | Endereços em cópia oculta. |
| `in.Subject` | `string` | Não | Linha de assunto do rascunho. |
| `in.Body` | `string` | Não | Texto ou HTML do corpo do rascunho, preservado sem remover espaços das pontas. |
| `in.IsHTML` | `*bool` | Não | Quando verdadeiro, grava o conteúdo do corpo como HTML. |
| `in.ThreadID` | `string` | Não | Identificador de uma conversa existente caso o rascunho seja uma resposta. |
| `in.IncludeSignature` | `*bool` | Não | Quando verdadeiro, anexa a assinatura configurada no Gmail ao corpo do rascunho. |
| `in.Timezone` | `string` | Não | Fuso horário IANA (como America/Sao_Paulo) usado na data citada de respostas. |
| `in.Attachments.Name` | `string` | Não | Nome original do arquivo exibido ao destinatário, sem quebras de linha nem separadores de pasta. |
| `in.Attachments.MIMEType` | `string` | Não | Tipo MIME válido no formato tipo/subtipo, como application/pdf ou text/plain. |
| `in.Attachments.Body` | `io.Reader` | Não | Leitor de fluxo com os bytes brutos do arquivo a enviar. |
| `in.UserID` | `string` | Não | Identificador opcional da caixa postal no Gmail (padrão 'me'). |

**Retorno:** `(ComposeDraftResult, *composio.Response, error)`. ComposeDraftResult com DraftID, MessageID, ThreadID, LogID e Raw, além da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DraftID` | `string` | Identificador do rascunho criado no Gmail. |
| `MessageID` | `string` | Identificador da mensagem interna associada ao rascunho, quando devolvido. |
| `ThreadID` | `string` | Identificador da conversa vinculada ao rascunho, quando presente. |
| `LogID` | `string` | Identificador do log de execução gerado pela Composio. |
| `Raw` | `json.RawMessage` | Carga JSON original retornada pela ferramenta na Composio. |

**Erros para tratar:**

- `ErrAttachmentsTooLarge`: Os anexos somam mais de 20 MiB; nenhum arquivo foi enviado. Reduza o tamanho total antes de tentar de novo.
- `ErrDraftResultUncertain`: O rascunho pode ter sido salvo, mas a resposta não trouxe draft_id. Liste os rascunhos da conta antes de criar outro.
- `ErrProviderAPI`: A API do Gmail recusou a gravação do rascunho. Leia *ProviderError para identificar o motivo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ComposeDraft(ctx, gmail.ComposeDraftInput{
	To:      "ana@example.com",
	Subject: "Proposta revisada",
	Body:    "Segue o resumo combinado na reunião.",
	Attachments: []gmail.AttachmentInput{
		{
			Name:     "resumo.txt",
			MIMEType: "text/plain",
			Body:     strings.NewReader("Resumo de exemplo"),
		},
	},
})
if err != nil {
	return err
}
fmt.Println(res.DraftID)
```

### Client.CreateDraft

Cria um novo rascunho na caixa do Gmail passando os parâmetros diretos da ferramenta.

**Quando usar:** Escolha quando já tiver o JSON de anexo pronto ou precisar controlar diretamente os campos brutos de GMAIL_CREATE_EMAIL_DRAFT.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateDraft(ctx context.Context, in CreateDraftParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.CC` | `[]string` | Não | Destinatários em cópia. |
| `in.BCC` | `[]string` | Não | Destinatários em cópia oculta. |
| `in.Body` | `string` | Não | Conteúdo do rascunho em texto puro ou HTML. |
| `in.IsHTML` | `*bool` | Não | Indica se o corpo deve ser interpretado como HTML. |
| `in.Subject` | `string` | Não | Assunto do rascunho. |
| `in.UserID` | `string` | Não | Caixa postal onde o rascunho será salvo (padrão 'me'). |
| `in.Timezone` | `string` | Não | Fuso horário IANA aplicado à citação de data quando há conversa vinculada. |
| `in.ThreadID` | `string` | Não | Identificador da conversa a responder; deixe vazio para iniciar uma nova. |
| `in.Attachment` | `json.RawMessage` | Não | Objeto ou lista JSON com metadados de anexos já enviados ao armazenamento da Composio. |
| `in.RecipientEmail` | `string` | Não | Endereço de e-mail do destinatário principal. |
| `in.ExtraRecipients` | `[]string` | Não | Destinatários extras no campo Para, além do principal. |
| `in.IncludeSignature` | `*bool` | Não | Controla se a assinatura configurada no remetente entra no corpo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados do rascunho criado, resposta HTTP da Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.CreateDraft(ctx, gmail.CreateDraftParams{
	UserID:         "me",
	RecipientEmail: "ana@example.com",
	Subject:        "Rascunho de acompanhamento",
	Body:           "Texto inicial do rascunho.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateFilter

Cria uma regra automática de filtro na conta do Gmail, alterando como futuras mensagens recebidas serão classificadas ou encaminhadas.

**Quando usar:** Use ao automatizar triagem de caixa postal, como aplicar marcadores ou pular a caixa de entrada para um remetente específico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateFilter(ctx context.Context, in CreateFilterParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Action` | `json.RawMessage` | Sim | Objeto JSON obrigatório definindo o que o Gmail faz com mensagens compatíveis (como adicionar marcadores ou encaminhar). |
| `in.UserID` | `string` | Não | Endereço da conta ou 'me' para criar o filtro na caixa autenticada. |
| `in.Criteria` | `json.RawMessage` | Sim | Objeto JSON obrigatório com as condições de correspondência (remetente, assunto, consulta ou tamanho). |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo a definição do filtro criado, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.CreateFilter(ctx, gmail.CreateFilterParams{
	UserID:   "me",
	Criteria: json.RawMessage(`{"from":"avisos@example.com"}`),
	Action:   json.RawMessage(`{"addLabelIds":["Label_10"]}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.CreateLabel

Cria um novo marcador personalizado na conta do Gmail com nome, cores e visibilidade opcionais.

**Quando usar:** Chame antes de classificar mensagens quando o marcador de destino ainda não existir na caixa postal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) CreateLabel(ctx context.Context, in CreateLabelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | E-mail do dono da conta ou 'me'. |
| `in.LabelName` | `string` | Sim | Nome obrigatório e único do novo marcador, sem vírgulas e com até 225 caracteres. |
| `in.TextColor` | `string` | Não | Cor hexadecimal do texto do marcador na paleta suportada pelo Gmail. |
| `in.BackgroundColor` | `string` | Não | Cor hexadecimal de fundo do marcador na paleta aceita pelo Gmail. |
| `in.LabelListVisibility` | `string` | Não | Define como o marcador aparece na barra lateral (por exemplo, labelShow ou labelHide). |
| `in.MessageListVisibility` | `string` | Não | Define se mensagens com o marcador aparecem na listagem (show ou hide). |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o identificador e metadados do marcador recém-criado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.CreateLabel(ctx, gmail.CreateLabelParams{
	UserID:              "me",
	LabelName:           "Financeiro",
	LabelListVisibility: "labelShow",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteDraft

Apaga permanentemente um rascunho salvo no Gmail. A exclusão não pode ser revertida e não é repetida automaticamente.

**Quando usar:** Acione quando um rascunho gerado por automação for descartado ou substituído por outro fluxo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteDraft(ctx context.Context, in DeleteDraftParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Caixa postal dona do rascunho (recomendado 'me'). |
| `in.DraftID` | `string` | Sim | Identificador imutável obrigatório do rascunho que será excluído. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult da confirmação, resposta HTTP da Composio e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.DeleteDraft(ctx, gmail.DeleteDraftParams{
	UserID:  "me",
	DraftID: "r1234567890",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteFilter

Remove permanentemente uma regra de filtro configurada na conta do Gmail. A exclusão não pode ser desfeita.

**Quando usar:** Use ao aposentar uma regra de triagem automática ou corrigir filtros duplicados na conta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteFilter(ctx context.Context, in DeleteFilterParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta ou 'me'. |
| `in.FilterID` | `string` | Sim | Identificador obrigatório do filtro a apagar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o status da remoção, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.DeleteFilter(ctx, gmail.DeleteFilterParams{
	UserID:   "me",
	FilterID: "ANe1BmjExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteLabel

Exclui permanentemente um marcador criado pelo usuário na conta do Gmail. Não remove as mensagens, mas a remoção do marcador é irreversível.

**Quando usar:** Use para limpar marcadores personalizados obsoletos na organização da caixa postal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteLabel(ctx context.Context, in DeleteLabelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Conta Gmail onde o marcador existe. |
| `in.LabelID` | `string` | Sim | Identificador obrigatório do marcador personalizado a remover da conta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o retorno da exclusão, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.DeleteLabel(ctx, gmail.DeleteLabelParams{
	UserID:  "me",
	LabelID: "Label_42",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteMessage

Apaga permanentemente uma única mensagem do Gmail sem passá-la pela lixeira. Operação irreversível e sem retentativa automática.

**Quando usar:** Reserve para casos em que a mensagem precisa ser removida definitivamente de imediato; para exclusão reversível, prefira MoveToTrash.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteMessage(ctx context.Context, in DeleteMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da caixa postal ou 'me'. |
| `in.MessageID` | `string` | Sim | Identificador obrigatório da mensagem a apagar sem enviar à lixeira. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando a chamada, resposta HTTP e eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.DeleteMessage(ctx, gmail.DeleteMessageParams{
	UserID:    "me",
	MessageID: "18f1a2b3c4d5e601",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DeleteThread

Exclui permanentemente toda uma conversa e todas as mensagens contidas nela, sem enviá-las à lixeira. Não pode ser desfeita.

**Quando usar:** Use somente quando toda a troca de mensagens da conversa puder ser eliminada de forma definitiva; caso contrário, use MoveThreadToTrash.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DeleteThread(ctx context.Context, in DeleteThreadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ID` | `string` | Sim | Identificador obrigatório da conversa que será removida. |
| `in.UserID` | `string` | Não | Endereço da conta Gmail ou 'me'. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult da execução, resposta HTTP da Composio e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.DeleteThread(ctx, gmail.DeleteThreadParams{
	UserID: "me",
	ID:     "18f1a2b3c4d5e600",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.DownloadAttachment

Baixa um anexo de e-mail, higieniza o nome do arquivo e decodifica automaticamente os bytes inline ou devolve a referência de arquivo retornada pela Composio.

**Quando usar:** Prefira este atalho sempre que precisar ler o conteúdo de um anexo sem tratar manualmente base64url nem campos variantes no JSON.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) DownloadAttachment(ctx context.Context, in DownloadAttachmentInput) (DownloadAttachmentResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.MessageID` | `string` | Sim | Identificador da mensagem que contém o anexo. |
| `in.AttachmentID` | `string` | Sim | Identificador interno do anexo no Gmail (não o nome do arquivo). |
| `in.FileName` | `string` | Sim | Nome esperado para o arquivo baixado, sem quebras de linha nem separadores de diretório. |
| `in.UserID` | `string` | Não | Caixa postal opcional no Gmail (padrão 'me'). |

**Retorno:** `(DownloadAttachmentResult, *composio.Response, error)`. DownloadAttachmentResult com FileName, MIMEType, Data, FilePath, Size, LogID e Raw, além da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `FileName` | `string` | Nome higienizado do arquivo, sempre sem componentes de caminho. |
| `MIMEType` | `string` | Tipo MIME informado para o anexo, quando disponível. |
| `Data` | `[]byte` | Bytes já decodificados do anexo quando a Composio retorna o conteúdo inline. |
| `FilePath` | `string` | Caminho local ou URL de download quando o retorno vem como referência de arquivo. |
| `Size` | `int64` | Tamanho em bytes do anexo, quando informado ou calculado. |
| `LogID` | `string` | Identificador do log de execução na Composio. |
| `Raw` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta. |

**Erros para tratar:**

- `ErrAttachmentContentMissing`: A resposta veio sem bytes inline e sem URL ou caminho de arquivo. Confira Raw e LogID.
- `ErrUnrecognizedResponse`: O payload retornado pela Composio não era um objeto JSON válido. Inspecione Raw e LogID.
- `ErrProviderAPI`: O Gmail recusou a leitura do anexo (por exemplo, ID de mensagem ou anexo inexistente).
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
att, _, err := client.DownloadAttachment(ctx, gmail.DownloadAttachmentInput{
	MessageID:    "18f1a2b3c4d5e601",
	AttachmentID: "ANGjdJ8Exemplo01",
	FileName:     "fatura.pdf",
})
if err != nil {
	return err
}
fmt.Println(att.FileName, len(att.Data))
```

### Client.FetchEmails

Pesquisa e recupera e-mails da caixa postal usando a sintaxe de busca do Gmail, marcadores e opções de detalhamento.

**Quando usar:** Use quando precisar controlar diretamente opções como IDsOnly, IncludePayload ou Verbose no retorno bruto; para resumos já tipados, prefira SearchMessages.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) FetchEmails(ctx context.Context, in FetchEmailsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Query` | `string` | Não | Expressão de busca avançada do Gmail, como 'from:ana@example.com is:unread'. |
| `in.UserID` | `string` | Não | Caixa postal consultada (padrão 'me'). |
| `in.Verbose` | `*bool` | Não | Quando falso, usa busca concorrente otimizada de metadados para reduzir latência. |
| `in.IDsOnly` | `*bool` | Não | Quando verdadeiro, devolve apenas os identificadores sem buscar os detalhes de cada mensagem. |
| `in.LabelIDs` | `[]string` | Não | Filtra mensagens que possuam simultaneamente todos os marcadores listados. |
| `in.PageToken` | `string` | Não | Cursor de paginação obtido na resposta anterior. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de mensagens retornadas por página. |
| `in.IncludePayload` | `*bool` | Não | Quando verdadeiro, inclui cabeçalhos completos, corpo e anexos; falso traz apenas metadados. |
| `in.IncludeSpamTrash` | `*bool` | Não | Quando verdadeiro, inclui mensagens de Spam e Lixeira nos resultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a página de mensagens e cursor nextPageToken em JSON, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limite := int64(10)
res, _, err := client.FetchEmails(ctx, gmail.FetchEmailsParams{
	UserID:     "me",
	Query:      "is:unread from:ana@example.com",
	MaxResults: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ForwardMessage

Encaminha uma mensagem existente do Gmail para novos destinatários finais, com texto adicional opcional. O envio não pode ser desfeito e nunca é repetido automaticamente.

**Quando usar:** Chame para repassar um e-mail recebido a outra pessoa ou equipe preservando o conteúdo original.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ForwardMessage(ctx context.Context, in ForwardMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.CC` | `[]string` | Não | Endereços em cópia. |
| `in.BCC` | `[]string` | Não | Endereços em cópia oculta. |
| `in.UserID` | `string` | Não | Conta de origem do envio (padrão 'me'). |
| `in.MessageID` | `string` | Sim | Identificador hexadecimal obrigatório da mensagem a encaminhar. |
| `in.Recipients` | `[]string` | Sim | Lista obrigatória de endereços que receberão o encaminhamento. |
| `in.AdditionalText` | `string` | Não | Texto opcional inserido antes do conteúdo encaminhado. |
| `in.IncludeSignature` | `*bool` | Não | Quando verdadeiro, adiciona a assinatura do remetente antes do trecho encaminhado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados da mensagem encaminhada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ForwardMessage(ctx, gmail.ForwardMessageParams{
	UserID:         "me",
	MessageID:      "18f1a2b3c4d5e601",
	Recipients:     []string{"bruno@example.com"},
	AdditionalText: "Encaminho para sua análise.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetAttachment

Solicita à ferramenta do Gmail na Composio o conteúdo bruto ou a referência de arquivo de um anexo específico.

**Quando usar:** Use quando quiser acessar o JSON original devolvido por GMAIL_GET_ATTACHMENT; para obter os bytes já decodificados, prefira DownloadAttachment.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetAttachment(ctx context.Context, in GetAttachmentParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Caixa postal onde a mensagem está armazenada. |
| `in.FileName` | `string` | Sim | Nome obrigatório sugerido para o arquivo do anexo. |
| `in.MessageID` | `string` | Sim | Identificador obrigatório da mensagem dona do anexo. |
| `in.AttachmentID` | `string` | Sim | Identificador interno obrigatório do anexo retornado no payload da mensagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo o payload bruto do anexo, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetAttachment(ctx, gmail.GetAttachmentParams{
	UserID:       "me",
	MessageID:    "18f1a2b3c4d5e601",
	AttachmentID: "ANGjdJ8Exemplo01",
	FileName:     "fatura.pdf",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetAutoForwarding

Consulta se o encaminhamento automático está ativo na conta e qual destino e ação estão configurados.

**Quando usar:** Use em auditorias de segurança ou antes de orientar mudanças no roteamento automático da caixa postal.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetAutoForwarding(ctx context.Context, in GetAutoForwardingParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta Gmail ou 'me'. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o objeto de configuração de encaminhamento automático, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetAutoForwarding(ctx, gmail.GetAutoForwardingParams{
	UserID: "me",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetContacts

Lista contatos salvos na conta Google vinculada, podendo incluir contatos sugeridos com quem houve troca de mensagens.

**Quando usar:** Use ao sincronizar agenda de contatos ou preencher sugestões de destinatários no seu sistema.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetContacts(ctx context.Context, in GetContactsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.PageToken` | `string` | Não | Token de paginação devolvido na consulta anterior. |
| `in.PersonFields` | `string` | Não | Lista separada por vírgulas dos campos desejados em cada contato, como 'names,emailAddresses'. |
| `in.ResourceName` | `string` | Não | Identificador do recurso de pessoa cujas conexões serão listadas (normalmente 'people/me'). |
| `in.IncludeOtherContacts` | `*bool` | Não | Quando verdadeiro, inclui também contatos sugeridos com quem houve interação. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a lista paginada de contatos em JSON, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
incluirOutros := true
res, _, err := client.GetContacts(ctx, gmail.GetContactsParams{
	ResourceName:         "people/me",
	PersonFields:         "names,emailAddresses",
	IncludeOtherContacts: &incluirOutros,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetDraft

Recupera os detalhes completos, cabeçalhos ou payload bruto de um rascunho pelo identificador.

**Quando usar:** Chame antes de editar ou disparar um rascunho para conferir destinatários, assunto e corpo atuais.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetDraft(ctx context.Context, in GetDraftParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Format` | `string` | Não | Nível de detalhe desejado: 'minimal', 'full', 'raw' ou 'metadata'. |
| `in.UserID` | `string` | Não | Endereço da conta ou 'me'. |
| `in.DraftID` | `string` | Sim | Identificador obrigatório do rascunho a consultar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a representação do rascunho no formato pedido, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetDraft(ctx, gmail.GetDraftParams{
	UserID:  "me",
	DraftID: "r1234567890",
	Format:  "full",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetFilter

Consulta os critérios e as ações configuradas em um filtro específico do Gmail.

**Quando usar:** Use ao inspecionar uma regra individual identificada previamente por ListFilters.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetFilter(ctx context.Context, in GetFilterParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ID` | `string` | Sim | Identificador obrigatório do filtro a buscar. |
| `in.UserID` | `string` | Não | Endereço da conta ou 'me'. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados do filtro encontrado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetFilter(ctx, gmail.GetFilterParams{
	UserID: "me",
	ID:     "ANe1BmjExemplo01",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetIMAPSettings

Lê as configurações atuais de acesso IMAP da conta Gmail, incluindo estado ativo e regra de exclusão.

**Quando usar:** Consulte antes de alterar preferências IMAP ou ao diagnosticar clientes de e-mail externos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetIMAPSettings(ctx context.Context, in GetIMAPSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta Gmail ou 'me'. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o estado atual do IMAP, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetIMAPSettings(ctx, gmail.GetIMAPSettingsParams{
	UserID: "me",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetLabel

Obtém nome, visibilidade, cores e contadores de mensagens e conversas de um marcador específico.

**Quando usar:** Use para checar quantos e-mails não lidos existem em um marcador ou conferir sua configuração antes de atualizá-lo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetLabel(ctx context.Context, in GetLabelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ID` | `string` | Sim | Identificador obrigatório do marcador consultado. |
| `in.UserID` | `string` | Não | Endereço da conta ou 'me'. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os detalhes do marcador, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetLabel(ctx, gmail.GetLabelParams{
	UserID: "me",
	ID:     "Label_10",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetLanguageSettings

Consulta a tag de idioma de exibição configurada atualmente na interface do Gmail.

**Quando usar:** Use para verificar o idioma da conta antes de ajustar preferências regionais ou gerar mensagens localizadas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetLanguageSettings(ctx context.Context, in GetLanguageSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta ou 'me'. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a configuração de idioma da caixa, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetLanguageSettings(ctx, gmail.GetLanguageSettingsParams{
	UserID: "me",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetMessage

Busca uma mensagem específica do Gmail pelo identificador, no nível de detalhe escolhido.

**Quando usar:** Use após uma listagem ou busca para abrir o corpo completo, cabeçalhos ou lista de anexos de um e-mail.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetMessage(ctx context.Context, in GetMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Format` | `string` | Não | Formato de retorno do conteúdo da mensagem, como 'full', 'metadata', 'minimal' ou 'raw'. |
| `in.UserID` | `string` | Não | Endereço da caixa postal ou 'me'. |
| `in.MessageID` | `string` | Sim | Identificador hexadecimal obrigatório da mensagem no Gmail. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados da mensagem solicitada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetMessage(ctx, gmail.GetMessageParams{
	UserID:    "me",
	MessageID: "18f1a2b3c4d5e601",
	Format:    "full",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetPOPSettings

Recupera as configurações atuais de acesso via protocolo POP da conta Gmail.

**Quando usar:** Consulte ao verificar se o download via POP está liberado e o que acontece com as mensagens baixadas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPOPSettings(ctx context.Context, in GetPOPSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta Gmail ou 'me'. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo as regras POP da conta, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetPOPSettings(ctx, gmail.GetPOPSettingsParams{
	UserID: "me",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetPeople

Obtém os dados de um perfil específico no Google Contatos ou pagina a lista de outros contatos recentes.

**Quando usar:** Use para consultar um contato pelo resource name ou fazer sincronização incremental de outros contatos com SyncToken.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetPeople(ctx context.Context, in GetPeopleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Sources` | `[]string` | Não | Tipos de fonte incluídos ao consultar outros contatos. |
| `in.PageSize` | `*int64` | Não | Quantidade de contatos retornados por página na listagem de outros contatos. |
| `in.PageToken` | `string` | Não | Cursor opaco da página anterior para continuar a listagem. |
| `in.SyncToken` | `string` | Não | Token de sincronização incremental para trazer apenas alterações desde a última leitura. |
| `in.PersonFields` | `string` | Não | Máscara separada por vírgulas indicando quais campos de pessoa retornar. |
| `in.ResourceName` | `string` | Não | Identificador da pessoa consultada, como 'people/me' ou 'people/c12345'. |
| `in.OtherContacts` | `*bool` | Não | Quando verdadeiro, lista pessoas com quem houve interação sem estarem salvas nos contatos principais. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o perfil ou página de contatos e eventual próximo token, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetPeople(ctx, gmail.GetPeopleParams{
	ResourceName: "people/me",
	PersonFields: "names,emailAddresses",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetProfile

Retorna o endereço de e-mail, o último historyId e os totais de mensagens e conversas da caixa postal.

**Quando usar:** Use no início de uma sincronização para descobrir o endereço real da conta e capturar o historyId de referência.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetProfile(ctx context.Context, in GetProfileParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta Gmail ou 'me'. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o perfil da caixa postal no Gmail, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetProfile(ctx, gmail.GetProfileParams{
	UserID: "me",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetSendAs

Consulta os detalhes de um endereço alternativo de envio (send-as) configurado na conta.

**Quando usar:** Chame para conferir assinatura, nome de exibição, status de verificação ou SMTP de um alias específico.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetSendAs(ctx context.Context, in GetSendAsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta principal ou 'me'. |
| `in.SendAsEmail` | `string` | Sim | Endereço de e-mail obrigatório do alias de envio consultado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a configuração do alias consultado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetSendAs(ctx, gmail.GetSendAsParams{
	UserID:      "me",
	SendAsEmail: "contato@example.com",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetThread

Busca uma conversa completa do Gmail pelo identificador, trazendo todas as mensagens encadeadas.

**Quando usar:** Use para reconstruir o contexto inteiro de um atendimento ou troca de e-mails antes de redigir uma resposta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetThread(ctx context.Context, in GetThreadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta ou 'me'. |
| `in.ThreadID` | `string` | Sim | Identificador hexadecimal obrigatório da conversa no Gmail. |
| `in.PageToken` | `string` | Não | Cursor opcional quando as mensagens da conversa retornarem paginadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as mensagens da conversa, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetThread(ctx, gmail.GetThreadParams{
	UserID:   "me",
	ThreadID: "18f1a2b3c4d5e600",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.GetVacationSettings

Consulta se a resposta automática de férias está habilitada e lê assunto, mensagem e período configurados.

**Quando usar:** Use para exibir o estado atual da ausência temporária ou antes de alterar o texto da resposta automática.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) GetVacationSettings(ctx context.Context, in GetVacationSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta Gmail ou 'me'. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as preferências de férias da conta, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.GetVacationSettings(ctx, gmail.GetVacationSettingsParams{
	UserID: "me",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ImportMessage

Importa uma mensagem RFC 2822 codificada em base64url para a caixa postal, passando pelos filtros e pela classificação de spam do Gmail.

**Quando usar:** Use em migrações de e-mail que precisam se comportar como entrega recebida, inclusive processando convites de agenda.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ImportMessage(ctx context.Context, in ImportMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Raw` | `string` | Sim | Conteúdo completo obrigatório da mensagem RFC 2822 codificado em base64url. |
| `in.Deleted` | `*bool` | Não | Quando verdadeiro, marca a mensagem como excluída permanentemente (visível apenas no Google Vault). |
| `in.UserID` | `string` | Não | Endereço da caixa postal de destino ou 'me'. |
| `in.NeverMarkSpam` | `*bool` | Não | Quando verdadeiro, impede que o classificador do Gmail mova a mensagem para Spam. |
| `in.InternalDateSource` | `string` | Não | Origem da data interna atribuída pelo Gmail à mensagem importada. |
| `in.ProcessForCalendar` | `*bool` | Não | Quando verdadeiro, processa convites de agenda embutidos na mensagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o identificador da mensagem importada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
nuncaSpam := true
res, _, err := client.ImportMessage(ctx, gmail.ImportMessageParams{
	UserID:        "me",
	Raw:           "RnJvbTogYW5hQGV4YW1wbGUuY29tDQpUbzogYnJ1bm9AZXhhbXBsZS5jb20NClN1YmplY3Q6IFRlc3RlDQoNCk9sYQ",
	NeverMarkSpam: &nuncaSpam,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.InsertMessage

Grava diretamente uma mensagem RFC 2822 na caixa postal sem executar filtros nem verificação de spam.

**Quando usar:** Use para arquivar ou restaurar mensagens históricas diretamente na caixa sem disparar regras automáticas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) InsertMessage(ctx context.Context, in InsertMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Raw` | `string` | Sim | Mensagem RFC 2822 completa e obrigatória em base64url. |
| `in.Deleted` | `*bool` | Não | Quando verdadeiro, marca a mensagem inserida como excluída permanentemente para fins de arquivo no Vault. |
| `in.UserID` | `string` | Não | Endereço da conta de destino ou 'me'. |
| `in.InternalDateSource` | `string` | Não | Define de onde o Gmail extrai a data interna da mensagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o identificador da mensagem inserida, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.InsertMessage(ctx, gmail.InsertMessageParams{
	UserID: "me",
	Raw:    "RnJvbTogYW5hQGV4YW1wbGUuY29tDQpUbzogYnJ1bm9AZXhhbXBsZS5jb20NClN1YmplY3Q6IEFycXVpdm8NCg0KQ29udGV1ZG8",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListCSEIdentities

Lista as identidades configuradas para criptografia do lado do cliente (CSE) na conta Google Workspace.

**Quando usar:** Use em ambientes corporativos com CSE habilitado para conferir quais endereços possuem identidade criptográfica.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListCSEIdentities(ctx context.Context, in ListCSEIdentitiesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço principal do solicitante ou 'me'. |
| `in.PageSize` | `*int64` | Não | Quantidade máxima de identidades por página. |
| `in.PageToken` | `string` | Não | Cursor de continuação obtido na página anterior. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a página de identidades CSE, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
tamanho := int64(20)
res, _, err := client.ListCSEIdentities(ctx, gmail.ListCSEIdentitiesParams{
	UserID:   "me",
	PageSize: &tamanho,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListCSEKeypairs

Lista os pares de chaves cadastrados para criptografia do lado do cliente (CSE) na caixa postal.

**Quando usar:** Consulte durante auditorias de chaves ou verificação de validade de certificados CSE.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListCSEKeypairs(ctx context.Context, in ListCSEKeypairsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço principal da conta ou 'me'. |
| `in.PageSize` | `*int64` | Não | Número máximo de pares de chaves devolvidos por página. |
| `in.PageToken` | `string` | Não | Token de paginação para avançar para a próxima página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os pares de chaves encontrados, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
tamanho := int64(20)
res, _, err := client.ListCSEKeypairs(ctx, gmail.ListCSEKeypairsParams{
	UserID:   "me",
	PageSize: &tamanho,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListDrafts

Lista os rascunhos armazenados na conta do Gmail, com opção de trazer apenas IDs ou detalhes completos.

**Quando usar:** Use para exibir rascunhos pendentes de revisão ou confirmar se um rascunho já existe após um erro incerto.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListDrafts(ctx context.Context, in ListDraftsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Identificador da caixa postal (padrão 'me'). |
| `in.Verbose` | `*bool` | Não | Quando verdadeiro, traz assunto, remetente, destinatário, corpo e data de cada rascunho. |
| `in.PageToken` | `string` | Não | Cursor de paginação da resposta anterior. |
| `in.MaxResults` | `*int64` | Não | Limite máximo de rascunhos retornados por página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a coleção paginada de rascunhos, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limite := int64(15)
detalhado := true
res, _, err := client.ListDrafts(ctx, gmail.ListDraftsParams{
	UserID:     "me",
	MaxResults: &limite,
	Verbose:    &detalhado,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListFilters

Enumera todas as regras de filtro de e-mail configuradas atualmente na conta.

**Quando usar:** Use antes de criar novos filtros para evitar regras conflitantes ou para auditar a triagem da caixa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListFilters(ctx context.Context, in ListFiltersParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta ou 'me'. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult contendo todos os filtros da conta, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ListFilters(ctx, gmail.ListFiltersParams{
	UserID: "me",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListForwardingAddresses

Lista todos os endereços de destino cadastrados para encaminhamento automático na conta Gmail.

**Quando usar:** Use para verificar quais endereços já estão autorizados e confirmados para receber encaminhamentos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListForwardingAddresses(ctx context.Context, in ListForwardingAddressesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta Gmail ou 'me'. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a relação de endereços de encaminhamento, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ListForwardingAddresses(ctx, gmail.ListForwardingAddressesParams{
	UserID: "me",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListHistory

Retorna os eventos incrementais ocorridos na caixa postal a partir de um StartHistoryID conhecido.

**Quando usar:** Use em sincronizações contínuas para capturar apenas mensagens novas, apagadas ou remarcadas sem reler toda a caixa.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListHistory(ctx context.Context, in ListHistoryParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da caixa postal ou 'me'. |
| `in.LabelID` | `string` | Não | Restringe os eventos retornados a mensagens que tenham este marcador. |
| `in.PageToken` | `string` | Não | Cursor para buscar a próxima página do histórico. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de registros de histórico por página. |
| `in.HistoryTypes` | `[]string` | Não | Lista opcional de tipos de evento para filtrar (como messageAdded ou labelAdded). |
| `in.StartHistoryID` | `string` | Sim | Ponto inicial obrigatório a partir do qual o Gmail retorna alterações posteriores. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a sequência de eventos de histórico e o novo historyId, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limite := int64(50)
res, _, err := client.ListHistory(ctx, gmail.ListHistoryParams{
	UserID:         "me",
	StartHistoryID: "987654",
	MaxResults:     &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListLabels

Lista todos os marcadores do sistema e personalizados existentes na conta do Gmail.

**Quando usar:** Chame para descobrir os IDs reais de marcadores antes de filtrar mensagens ou aplicar classificações.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListLabels(ctx context.Context, in ListLabelsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Conta Gmail cujos marcadores serão listados (padrão 'me'). |
| `in.IncludeDetails` | `*bool` | Não | Quando verdadeiro, busca contagens de mensagens e conversas lidas e não lidas de cada marcador. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a lista de marcadores e contadores opcionais, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
detalhes := true
res, _, err := client.ListLabels(ctx, gmail.ListLabelsParams{
	UserID:         "me",
	IncludeDetails: &detalhes,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListMessages

Lista mensagens do Gmail pela ferramenta legada GMAIL_LIST_MESSAGES, marcada como descontinuada no toolkit em favor de FetchEmails.

**Quando usar:** Mantenha apenas para compatibilidade com integrações antigas; em código novo, prefira FetchEmails ou SearchMessages.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListMessages(ctx context.Context, in ListMessagesParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Q` | `string` | Não | Consulta no formato de pesquisa do Gmail para filtrar resultados. |
| `in.UserID` | `string` | Não | Caixa postal consultada (padrão 'me'). |
| `in.LabelIDs` | `[]string` | Não | Filtra mensagens que possuam todos os marcadores informados. |
| `in.PageToken` | `string` | Não | Cursor para buscar a página seguinte. |
| `in.MaxResults` | `*int64` | Não | Número máximo de mensagens por página. |
| `in.IncludeSpamTrash` | `*bool` | Não | Quando verdadeiro, inclui mensagens de Spam e Lixeira. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a página de mensagens listadas, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limite := int64(10)
res, _, err := client.ListMessages(ctx, gmail.ListMessagesParams{
	UserID:     "me",
	Q:          "is:unread",
	MaxResults: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListSMIMEInfo

Lista as configurações e certificados S/MIME associados a um alias de envio específico.

**Quando usar:** Use ao verificar certificados de assinatura e criptografia S/MIME em contas corporativas.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListSMIMEInfo(ctx context.Context, in ListSMIMEInfoParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta principal ou 'me'. |
| `in.SendAsEmail` | `string` | Sim | Endereço obrigatório do alias de envio cujos certificados S/MIME serão consultados. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os certificados S/MIME vinculados ao endereço, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ListSMIMEInfo(ctx, gmail.ListSMIMEInfoParams{
	UserID:      "me",
	SendAsEmail: "contato@example.com",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListSendAs

Lista todos os endereços de envio (aliases) configurados na conta do Gmail.

**Quando usar:** Use para descobrir quais remetentes verificados podem ser preenchidos no campo From de novos e-mails.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListSendAs(ctx context.Context, in ListSendAsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta Gmail ou 'me'. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a relação de aliases send-as, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ListSendAs(ctx, gmail.ListSendAsParams{
	UserID: "me",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ListThreads

Lista conversas da caixa postal com filtro opcional na sintaxe de pesquisa do Gmail.

**Quando usar:** Use ao montar uma visualização agrupada por conversa em vez de listar e-mails isolados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ListThreads(ctx context.Context, in ListThreadsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Query` | `string` | Não | Consulta de pesquisa do Gmail, como 'from:ana@example.com is:unread'. |
| `in.UserID` | `string` | Não | Caixa postal consultada (padrão 'me'). |
| `in.Verbose` | `*bool` | Não | Quando falso, devolve apenas campos básicos da conversa (id, trecho e historyId). |
| `in.PageToken` | `string` | Não | Cursor devolvido na resposta anterior para paginação. |
| `in.MaxResults` | `*int64` | Não | Quantidade máxima de conversas por página. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a página de conversas e cursor de paginação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limite := int64(20)
res, _, err := client.ListThreads(ctx, gmail.ListThreadsParams{
	UserID:     "me",
	Query:      "label:INBOX",
	MaxResults: &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ModifyMessageLabels

Adiciona ou remove marcadores de uma única mensagem no Gmail.

**Quando usar:** Use para marcar uma mensagem como lida, arquivá-la removendo INBOX ou aplicar um marcador temático.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ModifyMessageLabels(ctx context.Context, in ModifyMessageLabelsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Caixa postal da mensagem (padrão 'me'). |
| `in.MessageID` | `string` | Sim | Identificador obrigatório da mensagem a alterar. |
| `in.AddLabelIDs` | `[]string` | Não | Identificadores de marcadores (não nomes de exibição) a aplicar na mensagem. |
| `in.RemoveLabelIDs` | `[]string` | Não | Identificadores de marcadores a retirar da mensagem. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a mensagem atualizada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ModifyMessageLabels(ctx, gmail.ModifyMessageLabelsParams{
	UserID:         "me",
	MessageID:      "18f1a2b3c4d5e601",
	AddLabelIDs:    []string{"Label_10"},
	RemoveLabelIDs: []string{"UNREAD"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ModifyThreadLabels

Adiciona ou remove marcadores em todas as mensagens de uma conversa do Gmail.

**Quando usar:** Use quando quiser arquivar, destacar ou categorizar uma troca inteira de mensagens de uma só vez.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ModifyThreadLabels(ctx context.Context, in ModifyThreadLabelsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Caixa postal alvo (padrão 'me'). |
| `in.ThreadID` | `string` | Sim | Identificador obrigatório da conversa a modificar. |
| `in.AddLabelIDs` | `[]string` | Não | Identificadores de marcadores a adicionar à conversa. |
| `in.RemoveLabelIDs` | `[]string` | Não | Identificadores de marcadores a remover da conversa. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados atualizados da conversa, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ModifyThreadLabels(ctx, gmail.ModifyThreadLabelsParams{
	UserID:         "me",
	ThreadID:       "18f1a2b3c4d5e600",
	AddLabelIDs:    []string{"Label_10"},
	RemoveLabelIDs: []string{"INBOX"},
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.MoveThreadToTrash

Move uma conversa inteira e todas as suas mensagens para a lixeira do Gmail.

**Quando usar:** Prefira esta ação em vez de DeleteThread quando quiser permitir recuperação posterior na lixeira.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MoveThreadToTrash(ctx context.Context, in MoveThreadToTrashParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta ou 'me'. |
| `in.ThreadID` | `string` | Sim | Identificador obrigatório da conversa que vai para a lixeira. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o estado da conversa movida, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.MoveThreadToTrash(ctx, gmail.MoveThreadToTrashParams{
	UserID:   "me",
	ThreadID: "18f1a2b3c4d5e600",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.MoveToTrash

Move uma única mensagem para a lixeira do Gmail de forma reversível até o esvaziamento.

**Quando usar:** Use para descartar um e-mail preservando a possibilidade de restauração com UntrashMessage.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) MoveToTrash(ctx context.Context, in MoveToTrashParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta ou 'me'. |
| `in.MessageID` | `string` | Sim | Identificador hexadecimal obrigatório da mensagem a mover para a lixeira. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a confirmação da movimentação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.MoveToTrash(ctx, gmail.MoveToTrashParams{
	UserID:    "me",
	MessageID: "18f1a2b3c4d5e601",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.PatchLabel

Atualiza parcialmente um marcador existente do Gmail, alterando apenas os campos enviados.

**Quando usar:** Use para renomear ou trocar apenas a visibilidade de um marcador sem reenviar todas as outras propriedades.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PatchLabel(ctx context.Context, in PatchLabelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ID` | `string` | Sim | Identificador obrigatório do marcador a ajustar. |
| `in.Name` | `string` | Não | Novo nome de exibição do marcador. |
| `in.Color` | `json.RawMessage` | Não | Objeto JSON com cores de texto e fundo do marcador. |
| `in.UserID` | `string` | Sim | Identificador obrigatório da conta Gmail (como 'me' ou e-mail do usuário). |
| `in.LabelListVisibility` | `string` | Não | Visibilidade do marcador na barra lateral do Gmail. |
| `in.MessageListVisibility` | `string` | Não | Visibilidade das mensagens com esse marcador na lista de e-mails. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o marcador modificado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.PatchLabel(ctx, gmail.PatchLabelParams{
	UserID: "me",
	ID:     "Label_10",
	Name:   "Financeiro 2027",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.PatchSendAs

Modifica parcialmente as configurações de um endereço alternativo de envio (send-as) na conta do Gmail.

**Quando usar:** Use para atualizar somente a assinatura ou o nome de exibição de um alias sem sobrescrever o restante.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) PatchSendAs(ctx context.Context, in PatchSendAsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Conta principal dona do alias (padrão 'me'). |
| `in.SMTPMSA` | `json.RawMessage` | Não | Objeto JSON com configuração de servidor SMTP externo para retransmissão. |
| `in.Signature` | `string` | Não | Assinatura HTML opcional anexada nas mensagens compostas com este endereço. |
| `in.IsDefault` | `*bool` | Não | Define se este endereço passa a ser o remetente padrão da conta. |
| `in.DisplayName` | `string` | Não | Nome exibido no cabeçalho From ao enviar por este endereço. |
| `in.SendAsEmail` | `string` | Sim | Endereço obrigatório do alias de envio que será ajustado. |
| `in.TreatAsAlias` | `*bool` | Não | Indica se o Gmail deve tratar este endereço como alias do e-mail principal. |
| `in.ReplyToAddress` | `string` | Não | Endereço opcional incluído no cabeçalho Reply-To das mensagens enviadas. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados atualizados do alias, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.PatchSendAs(ctx, gmail.PatchSendAsParams{
	UserID:      "me",
	SendAsEmail: "contato@example.com",
	DisplayName: "Equipe de Atendimento",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.RemoveLabel

Exclui permanentemente um marcador criado pelo usuário pela ferramenta legada GMAIL_REMOVE_LABEL (descontinuada). A ação é irreversível.

**Quando usar:** Use somente se precisar manter compatibilidade com código antigo; em novas integrações, chame DeleteLabel.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) RemoveLabel(ctx context.Context, in RemoveLabelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Caixa postal dona do marcador (padrão 'me'). |
| `in.LabelID` | `string` | Sim | Identificador obrigatório do marcador do usuário a apagar permanentemente. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a resposta da exclusão, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.RemoveLabel(ctx, gmail.RemoveLabelParams{
	UserID:  "me",
	LabelID: "Label_42",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.ReplyThread

Valida cabeçalhos e anexos, envia arquivos ao armazenamento da Composio e dispara uma resposta ao destinatário final em uma conversa existente. O envio não pode ser desfeito e nunca é repetido automaticamente.

**Quando usar:** Prefira este atalho ao responder conversas com ou sem anexos para receber MessageID e ThreadID já interpretados.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReplyThread(ctx context.Context, in ReplyThreadInput) (ReplyThreadResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ThreadID` | `string` | Sim | Identificador obrigatório da conversa existente a responder. |
| `in.To` | `string` | Não | Endereço opcional do destinatário principal da resposta. |
| `in.ExtraRecipients` | `[]string` | Não | Destinatários adicionais no campo Para; requer o destinatário principal preenchido. |
| `in.CC` | `[]string` | Não | Endereços em cópia. |
| `in.BCC` | `[]string` | Não | Endereços em cópia oculta. |
| `in.Body` | `string` | Não | Corpo obrigatório da resposta em texto puro ou HTML, enviado sem aparar espaços. |
| `in.IsHTML` | `*bool` | Não | Quando verdadeiro, envia o corpo formatado como HTML. |
| `in.IncludeSignature` | `*bool` | Não | Quando verdadeiro, inclui a assinatura configurada no Gmail. |
| `in.Timezone` | `string` | Não | Fuso horário IANA usado na linha de citação da resposta. |
| `in.Attachments.Name` | `string` | Não | Nome original do arquivo exibido ao destinatário, sem quebras de linha nem separadores de pasta. |
| `in.Attachments.MIMEType` | `string` | Não | Tipo MIME válido no formato tipo/subtipo, como application/pdf ou text/plain. |
| `in.Attachments.Body` | `io.Reader` | Não | Leitor de fluxo com os bytes brutos do arquivo a enviar. |
| `in.UserID` | `string` | Não | Caixa postal opcional no Gmail (padrão 'me'). |

**Retorno:** `(ReplyThreadResult, *composio.Response, error)`. ReplyThreadResult com MessageID, ThreadID, LogID e Raw, além da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MessageID` | `string` | Identificador da resposta enviada no Gmail. |
| `ThreadID` | `string` | Identificador da conversa respondida. |
| `LogID` | `string` | Identificador do log de execução na Composio. |
| `Raw` | `json.RawMessage` | Carga JSON original devolvida pela ferramenta. |

**Erros para tratar:**

- `ErrAttachmentsTooLarge`: O tamanho somado dos anexos excedeu 20 MiB e nenhum arquivo foi enviado. Diminua os anexos antes de repetir.
- `ErrSendResultUncertain`: A resposta pode já ter sido entregue, mas o retorno veio sem message_id. Confira a pasta Enviados antes de reenviar.
- `ErrProviderAPI`: A API do Gmail recusou o envio da resposta. Inspecione *ProviderError para diagnosticar o problema.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ReplyThread(ctx, gmail.ReplyThreadInput{
	ThreadID: "18f1a2b3c4d5e600",
	To:       "ana@example.com",
	Body:     "Confirmado, podemos seguir com o cronograma.",
})
if err != nil {
	return err
}
fmt.Println(res.MessageID, res.ThreadID)
```

### Client.ReplyToThread

Envia diretamente uma resposta ao destinatário final dentro de uma conversa existente no Gmail. Não pode ser desfeita e nunca é repetida automaticamente.

**Quando usar:** Use quando já tiver o JSON de anexo pronto ou precisar enviar os parâmetros brutos de GMAIL_REPLY_TO_THREAD; nos demais casos, prefira ReplyThread.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) ReplyToThread(ctx context.Context, in ReplyToThreadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.CC` | `[]string` | Não | Endereços em cópia. |
| `in.BCC` | `[]string` | Não | Endereços em cópia oculta. |
| `in.IsHTML` | `*bool` | Não | Indica se o texto da resposta está em HTML. |
| `in.UserID` | `string` | Não | Conta remetente da resposta (padrão 'me'). |
| `in.Timezone` | `string` | Não | Fuso horário IANA para a data exibida na citação. |
| `in.ThreadID` | `string` | Sim | Identificador obrigatório da conversa a responder. |
| `in.Attachment` | `json.RawMessage` | Não | Objeto ou lista JSON com anexos já enviados ao armazenamento da Composio. |
| `in.MessageBody` | `string` | Não | Conteúdo da resposta em texto simples ou HTML. |
| `in.RecipientEmail` | `string` | Não | Endereço de e-mail do destinatário principal. |
| `in.ExtraRecipients` | `[]string` | Não | Destinatários extras no campo Para. |
| `in.IncludeSignature` | `*bool` | Não | Quando verdadeiro, inclui a assinatura de e-mail da conta. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a resposta bruta do envio, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.ReplyToThread(ctx, gmail.ReplyToThreadParams{
	UserID:         "me",
	ThreadID:       "18f1a2b3c4d5e600",
	RecipientEmail: "ana@example.com",
	MessageBody:    "Recebido, obrigado pelo retorno.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SearchMessages

Pesquisa mensagens no Gmail e devolve uma lista tipada de resumos com remetente, assunto, trecho, marcadores e cursor de paginação.

**Quando usar:** Prefira este atalho para listar ou filtrar e-mails no código Go sem precisar decodificar manualmente o JSON bruto de FetchEmails.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchMessages(ctx context.Context, in SearchMessagesInput) (SearchMessagesResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Query` | `string` | Não | Consulta na sintaxe de busca do Gmail, como 'is:unread has:attachment'. |
| `in.LabelIDs` | `[]string` | Não | Filtra apenas mensagens que contenham todos os marcadores indicados. |
| `in.MaxResults` | `int64` | Não | Limite positivo de mensagens devolvidas por página. |
| `in.PageToken` | `string` | Não | Cursor retornado em uma busca anterior para carregar a página seguinte. |
| `in.IncludeSpamTrash` | `*bool` | Não | Quando verdadeiro, inclui mensagens de Spam e Lixeira na pesquisa. |
| `in.UserID` | `string` | Não | Caixa postal opcional a pesquisar (padrão 'me'). |

**Retorno:** `(SearchMessagesResult, *composio.Response, error)`. SearchMessagesResult com Messages, NextPageToken, LogID e Raw, além da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Messages` | `[]MessageSummary` | Lista de resumos das mensagens encontradas na página atual. |
| `NextPageToken` | `string` | Cursor para solicitar a próxima página de resultados, quando houver. |
| `LogID` | `string` | Identificador do log de execução na Composio. |
| `Raw` | `json.RawMessage` | Resposta JSON original devolvida pela ferramenta. |

**Erros para tratar:**

- `ErrUnrecognizedResponse`: A resposta da ferramenta não continha uma chave de lista nem metadados esperados, ou trouxe um item inválido. Analise Raw e LogID.
- `ErrProviderAPI`: A API do Gmail rejeitou a consulta ou retornou erro de cota/permissão. Inspecione *ProviderError.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.SearchMessages(ctx, gmail.SearchMessagesInput{
	Query:      "is:unread has:attachment",
	MaxResults: 10,
})
if err != nil {
	return err
}
for _, m := range res.Messages {
	fmt.Println(m.ID, m.Subject)
}
```

### Client.SearchPeople

Pesquisa contatos salvos e opcionais outros contatos da conta Google por nome, e-mail, telefone ou empresa.

**Quando usar:** Use ao implementar busca rápida de destinatários ou localizar o resource name de um contato antes de atualizá-lo.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SearchPeople(ctx context.Context, in SearchPeopleParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Query` | `string` | Sim | Termo obrigatório de busca comparado contra nomes, apelidos, e-mails, telefones e empresas. |
| `in.PageSize` | `*int64` | Não | Número máximo de contatos retornados (valores acima de 30 são limitados a 30 pela API). |
| `in.PersonFields` | `string` | Não | Campos de pessoa separados por vírgulas a retornar, como 'names,emailAddresses'. |
| `in.OtherContacts` | `*bool` | Não | Quando verdadeiro, pesquisa tanto contatos salvos quanto outros contatos recentes. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os contatos compatíveis com a consulta, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
limite := int64(10)
res, _, err := client.SearchPeople(ctx, gmail.SearchPeopleParams{
	Query:        "ana@example.com",
	PersonFields: "names,emailAddresses",
	PageSize:     &limite,
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendDraft

Dispara imediatamente um rascunho salvo no Gmail para os destinatários finais configurados nele. O envio é irreversível e nunca é repetido automaticamente.

**Quando usar:** Acione depois que um rascunho montado previamente passar por revisão humana ou aprovação no sistema.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendDraft(ctx context.Context, in SendDraftParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta dona do rascunho ou 'me'. |
| `in.DraftID` | `string` | Sim | Identificador obrigatório do rascunho que será disparado. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados da mensagem enviada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.SendDraft(ctx, gmail.SendDraftParams{
	UserID:  "me",
	DraftID: "r1234567890",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendEmail

Envia diretamente um novo e-mail ao destinatário final pela conta Gmail conectada. A entrega não pode ser desfeita e nunca é repetida automaticamente.

**Quando usar:** Use quando precisar chamar GMAIL_SEND_EMAIL com parâmetros brutos; para validação de cabeçalhos, anexos e IDs interpretados, prefira SendMessage.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendEmail(ctx context.Context, in SendEmailParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.CC` | `[]string` | Não | Endereços em cópia. |
| `in.BCC` | `[]string` | Não | Endereços em cópia oculta. |
| `in.Body` | `string` | Não | Conteúdo da mensagem em texto simples ou HTML. |
| `in.IsHTML` | `*bool` | Não | Quando verdadeiro, indica que o corpo contém marcação HTML. |
| `in.Subject` | `string` | Não | Linha de assunto do e-mail. |
| `in.UserID` | `string` | Não | Caixa postal remetente (padrão 'me'). |
| `in.Attachment` | `json.RawMessage` | Não | Objeto ou lista JSON de anexos previamente enviados ao armazenamento da Composio. |
| `in.FromEmail` | `string` | Não | Endereço verificado usado no cabeçalho From quando diferente do padrão. |
| `in.RecipientEmail` | `string` | Não | Endereço do destinatário principal. |
| `in.ExtraRecipients` | `[]string` | Não | Destinatários principais adicionais além do endereço primário. |
| `in.IncludeSignature` | `*bool` | Não | Quando verdadeiro, anexa a assinatura do remetente ao corpo. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o payload bruto do envio, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.SendEmail(ctx, gmail.SendEmailParams{
	UserID:         "me",
	RecipientEmail: "ana@example.com",
	Subject:        "Atualização do pedido",
	Body:           "Seu pedido foi separado para envio.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.SendMessage

Valida destinatários, cabeçalhos e anexos, faz upload dos arquivos na Composio e envia um novo e-mail ao destinatário final. O envio não pode ser desfeito e nunca é repetido automaticamente.

**Quando usar:** Prefira este atalho como caminho principal para enviar e-mails com ou sem anexos recebendo MessageID e ThreadID prontos.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) SendMessage(ctx context.Context, in SendMessageInput) (SendMessageResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.To` | `string` | Não | Endereço de e-mail do destinatário principal. |
| `in.ExtraRecipients` | `[]string` | Não | Destinatários extras no campo Para; requer destinatário principal preenchido. |
| `in.CC` | `[]string` | Não | Endereços em cópia. |
| `in.BCC` | `[]string` | Não | Endereços em cópia oculta. |
| `in.From` | `string` | Não | Alias de envio verificado opcional para o cabeçalho From. |
| `in.Subject` | `string` | Não | Assunto do e-mail (ao menos assunto ou corpo deve estar preenchido). |
| `in.Body` | `string` | Não | Corpo da mensagem em texto simples ou HTML, mantido sem aparar espaços. |
| `in.IsHTML` | `*bool` | Não | Quando verdadeiro, envia o corpo como HTML. |
| `in.IncludeSignature` | `*bool` | Não | Quando verdadeiro, inclui a assinatura configurada no Gmail. |
| `in.Attachments.Name` | `string` | Não | Nome original do arquivo exibido ao destinatário, sem quebras de linha nem separadores de pasta. |
| `in.Attachments.MIMEType` | `string` | Não | Tipo MIME válido no formato tipo/subtipo, como application/pdf ou text/plain. |
| `in.Attachments.Body` | `io.Reader` | Não | Leitor de fluxo com os bytes brutos do arquivo a enviar. |
| `in.UserID` | `string` | Não | Caixa postal opcional no Gmail (padrão 'me'). |

**Retorno:** `(SendMessageResult, *composio.Response, error)`. SendMessageResult com MessageID, ThreadID, LogID e Raw, além da resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MessageID` | `string` | Identificador da mensagem enviada no Gmail. |
| `ThreadID` | `string` | Identificador da conversa criada para o envio, quando retornado. |
| `LogID` | `string` | Identificador do log de execução na Composio. |
| `Raw` | `json.RawMessage` | Payload JSON original devolvido pela ferramenta. |

**Erros para tratar:**

- `ErrAttachmentsTooLarge`: A soma dos anexos ultrapassou 20 MiB; nenhum arquivo foi enviado. Reduza o tamanho total antes de tentar novamente.
- `ErrSendResultUncertain`: A chamada retornou sucesso sem message_id. O e-mail pode já ter saído; confira a pasta Enviados antes de reenviar.
- `ErrProviderAPI`: A API do Gmail recusou o envio (por exemplo, remetente não autorizado ou cota excedida). Inspecione *ProviderError.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.SendMessage(ctx, gmail.SendMessageInput{
	To:      "ana@example.com",
	Subject: "Confirmação de cadastro",
	Body:    "Olá, seu acesso já está liberado.",
})
if err != nil {
	return err
}
fmt.Println(res.MessageID)
```

### Client.StopWatch

Interrompe as notificações push (watch) ativas configuradas na caixa postal do Gmail.

**Quando usar:** Chame ao desativar webhooks ou encerrar a integração de uma conta que recebia eventos em tempo real do Gmail.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) StopWatch(ctx context.Context, in StopWatchParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta Gmail ou 'me'. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult confirmando o cancelamento das notificações, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.StopWatch(ctx, gmail.StopWatchParams{
	UserID: "me",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UntrashMessage

Remove uma mensagem específica da lixeira do Gmail, devolvendo-a à caixa postal.

**Quando usar:** Use para desfazer um descarte feito por MoveToTrash enquanto a mensagem ainda estiver na lixeira.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UntrashMessage(ctx context.Context, in UntrashMessageParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Caixa postal onde está a mensagem (padrão 'me'). |
| `in.MessageID` | `string` | Sim | Identificador hexadecimal obrigatório da mensagem a restaurar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o estado restaurado da mensagem, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.UntrashMessage(ctx, gmail.UntrashMessageParams{
	UserID:    "me",
	MessageID: "18f1a2b3c4d5e601",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UntrashThread

Restaura uma conversa inteira e todas as suas mensagens que estavam na lixeira do Gmail.

**Quando usar:** Use para recuperar uma conversa descartada com MoveThreadToTrash.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UntrashThread(ctx context.Context, in UntrashThreadParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta ou 'me'. |
| `in.ThreadID` | `string` | Sim | Identificador obrigatório da conversa a restaurar. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados da conversa restaurada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.UntrashThread(ctx, gmail.UntrashThreadParams{
	UserID:   "me",
	ThreadID: "18f1a2b3c4d5e600",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateContact

Atualiza os campos selecionados de um contato salvo no Google Contatos vinculado à conta.

**Quando usar:** Chame depois de consultar o contato (para obter etag e metadata.sources) quando precisar corrigir nome, e-mail ou telefone.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateContact(ctx context.Context, in UpdateContactParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Person` | `json.RawMessage` | Sim | Objeto JSON obrigatório com metadata.sources e os novos valores do contato. |
| `in.Sources` | `[]string` | Não | Tipos de fonte incluídos no contato retornado. |
| `in.PersonFields` | `string` | Não | Máscara de campos de pessoa devolvidos na resposta após a gravação. |
| `in.ResourceName` | `string` | Sim | Identificador obrigatório do contato no formato people/{id}. |
| `in.UpdatePersonFields` | `string` | Sim | Máscara obrigatória separada por vírgulas indicando quais campos serão substituídos. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o contato atualizado após a gravação, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.UpdateContact(ctx, gmail.UpdateContactParams{
	ResourceName:       "people/c123456789",
	UpdatePersonFields: "names",
	Person:             json.RawMessage(`{"etag":"%EgUB","names":[{"givenName":"Ana","familyName":"Silva"}]}`),
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateDraft

Substitui assunto, corpo, destinatários ou anexos de um rascunho existente no Gmail.

**Quando usar:** Use para revisar ou complementar um rascunho salvo antes de dispará-lo com SendDraft.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateDraft(ctx context.Context, in UpdateDraftParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.CC` | `[]string` | Não | Endereços em cópia. |
| `in.BCC` | `[]string` | Não | Endereços em cópia oculta. |
| `in.Body` | `string` | Não | Novo conteúdo do rascunho em texto puro ou HTML. |
| `in.IsHTML` | `*bool` | Não | Indica se o novo corpo está em formato HTML. |
| `in.Subject` | `string` | Não | Novo assunto do rascunho. |
| `in.UserID` | `string` | Não | Caixa postal dona do rascunho (padrão 'me'). |
| `in.DraftID` | `string` | Sim | Identificador obrigatório do rascunho a atualizar. |
| `in.ThreadID` | `string` | Não | Identificador de conversa existente vinculada ao rascunho. |
| `in.Attachment` | `json.RawMessage` | Não | Objeto ou lista JSON com metadados de anexos já enviados. |
| `in.RecipientEmail` | `string` | Não | Endereço do destinatário principal. |
| `in.ExtraRecipients` | `[]string` | Não | Destinatários adicionais no campo Para. |
| `in.IncludeSignature` | `*bool` | Não | Quando verdadeiro, inclui a assinatura configurada no Gmail. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o rascunho atualizado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.UpdateDraft(ctx, gmail.UpdateDraftParams{
	UserID:         "me",
	DraftID:        "r1234567890",
	RecipientEmail: "ana@example.com",
	Subject:        "Proposta atualizada",
	Body:           "Versão revisada pronta para envio.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateIMAPSettings

Altera as configurações de acesso IMAP da conta Gmail, podendo habilitar, desabilitar ou mudar o comportamento de exclusão.

**Quando usar:** Use ao padronizar ou restringir o acesso IMAP de uma caixa postal via automação.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateIMAPSettings(ctx context.Context, in UpdateIMAPSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.Enabled` | `*bool` | Não | Habilita ou desabilita o acesso IMAP para a conta. |
| `in.UserID` | `string` | Não | Endereço da conta Gmail ou 'me'. |
| `in.AutoExpunge` | `*bool` | Não | Quando verdadeiro, aplica imediatamente a ação de exclusão ao apagar via IMAP. |
| `in.MaxFolderSize` | `*int64` | Não | Limite opcional de mensagens visíveis por pasta IMAP. |
| `in.ExpungeBehavior` | `string` | Não | Comportamento ao excluir uma mensagem da última pasta IMAP visível (como archive ou trash). |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as novas configurações IMAP gravadas, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
habilitado := true
res, _, err := client.UpdateIMAPSettings(ctx, gmail.UpdateIMAPSettingsParams{
	UserID:          "me",
	Enabled:         &habilitado,
	ExpungeBehavior: "archive",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateLabel

Atualiza nome, cores e visibilidade de um marcador existente na conta do Gmail.

**Quando usar:** Use quando quiser gravar o conjunto completo de atributos de um marcador; para ajustes parciais, prefira PatchLabel.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateLabel(ctx context.Context, in UpdateLabelParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.ID` | `string` | Sim | Identificador obrigatório do marcador a atualizar. |
| `in.Name` | `string` | Não | Nome de exibição atualizado do marcador. |
| `in.Color` | `json.RawMessage` | Não | Objeto JSON com a combinação de cores do marcador. |
| `in.UserID` | `string` | Não | Endereço da conta ou 'me'. |
| `in.LabelListVisibility` | `string` | Não | Modo de exibição do marcador na barra lateral. |
| `in.MessageListVisibility` | `string` | Não | Modo de exibição das mensagens com este marcador na lista. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o marcador atualizado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.UpdateLabel(ctx, gmail.UpdateLabelParams{
	UserID:              "me",
	ID:                  "Label_10",
	Name:                "Financeiro",
	LabelListVisibility: "labelShow",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateLanguageSettings

Altera o idioma de exibição configurado na conta do Gmail.

**Quando usar:** Use ao provisionar ou ajustar a preferência de idioma da interface de uma conta conectada.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateLanguageSettings(ctx context.Context, in UpdateLanguageSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta ou 'me'. |
| `in.DisplayLanguage` | `string` | Sim | Tag de idioma RFC 3066 obrigatória, como 'pt-BR', 'en-GB' ou 'es'. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o idioma salvo na conta, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.UpdateLanguageSettings(ctx, gmail.UpdateLanguageSettingsParams{
	UserID:          "me",
	DisplayLanguage: "pt-BR",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdatePOPSettings

Modifica as configurações de acesso via protocolo POP da conta Gmail, alterando quais mensagens ficam disponíveis e o destino após o download.

**Quando usar:** Use para ativar, limitar ou desligar o acesso POP de acordo com a política de segurança da conta.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdatePOPSettings(ctx context.Context, in UpdatePOPSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta Gmail ou 'me'. |
| `in.Disposition` | `string` | Não | Ação executada no Gmail após a mensagem ser baixada via POP (como leaveInInbox, archive ou trash). |
| `in.AccessWindow` | `string` | Não | Faixa de mensagens acessível via POP (como disabled, fromNowOn ou allMail). |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com as configurações POP atualizadas, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.UpdatePOPSettings(ctx, gmail.UpdatePOPSettingsParams{
	UserID:       "me",
	AccessWindow: "fromNowOn",
	Disposition:  "leaveInInbox",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateSendAs

Atualiza as configurações de um alias de envio (send-as) da conta Gmail, como nome de exibição, assinatura e endereço de resposta.

**Quando usar:** Use ao redefinir por completo um endereço alternativo de envio; para alterar apenas um campo, prefira PatchSendAs.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateSendAs(ctx context.Context, in UpdateSendAsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta principal ou 'me'. |
| `in.SMTPMSA` | `json.RawMessage` | Não | Objeto JSON com dados de retransmissão SMTP, quando aplicável. |
| `in.Signature` | `string` | Não | Assinatura HTML opcional associada ao endereço. |
| `in.IsDefault` | `*bool` | Não | Define se este endereço vira o remetente padrão da caixa. |
| `in.DisplayName` | `string` | Não | Nome de remetente exibido no cabeçalho From. |
| `in.SendAsEmail` | `string` | Sim | Endereço obrigatório do alias de envio que será atualizado. |
| `in.TreatAsAlias` | `*bool` | Não | Define se o endereço é tratado como alias do e-mail principal. |
| `in.ReplyToAddress` | `string` | Não | Endereço opcional para o cabeçalho Reply-To. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com o alias de envio salvo, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
res, _, err := client.UpdateSendAs(ctx, gmail.UpdateSendAsParams{
	UserID:         "me",
	SendAsEmail:    "contato@example.com",
	DisplayName:    "Atendimento Exemplo",
	ReplyToAddress: "suporte@example.com",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.UpdateVacationSettings

Ativa, altera ou desliga a resposta automática de férias na conta do Gmail.

**Quando usar:** Use para programar mensagens de ausência em períodos de recesso ou desligar o aviso ao retornar.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) UpdateVacationSettings(ctx context.Context, in UpdateVacationSettingsParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in.UserID` | `string` | Não | Endereço da conta Gmail ou 'me'. |
| `in.EndTime` | `string` | Não | Instante final opcional em milissegundos Unix para encerrar a resposta automática. |
| `in.StartTime` | `string` | Não | Instante inicial opcional em milissegundos Unix para começar a responder. |
| `in.EnableAutoReply` | `*bool` | Não | Liga ou desliga o envio automático de respostas de ausência. |
| `in.ResponseSubject` | `string` | Não | Assunto opcional usado nas respostas automáticas enviadas. |
| `in.ResponseBodyHTML` | `string` | Não | Texto da resposta automática em HTML. |
| `in.RestrictToDomain` | `*bool` | Não | Quando verdadeiro, restringe as respostas a endereços do mesmo domínio. |
| `in.RestrictToContacts` | `*bool` | Não | Quando verdadeiro, responde apenas a remetentes presentes nos contatos. |
| `in.ResponseBodyPlainText` | `string` | Não | Texto da resposta automática em formato simples. |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com a configuração de férias gravada, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
ativo := true
res, _, err := client.UpdateVacationSettings(ctx, gmail.UpdateVacationSettingsParams{
	UserID:                "me",
	EnableAutoReply:       &ativo,
	ResponseSubject:       "Fora do escritório",
	ResponseBodyPlainText: "Retorno em breve e respondo sua mensagem.",
})
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

### Client.Version

Retorna a versão do toolkit do Gmail atualmente fixada nesta instância do cliente.

**Quando usar:** Chame em logs de inicialização ou diagnósticos para confirmar qual versão do toolkit está sendo enviada à Composio.

**Rota da API:** Leitura local do campo configurado no cliente Go, sem requisição de rede nem chamada à Composio.

```go
func (c *Client) Version() string
```

**Retorno:** `string`. String com a versão ativa do toolkit (padrão DefaultVersion).

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
versao := client.Version()
fmt.Println(versao)
```

### Client.WhoAmI

Consulta a identidade da conta Gmail autenticada na conexão ativa da Composio.

**Quando usar:** Use para validar a conexão logo após autenticar uma conta ou exibir qual usuário está conectado.

**Rota da API:** Passa pelo Composio, sem endereço HTTP próprio.

```go
func (c *Client) WhoAmI(ctx context.Context, in WhoAmIParams) (ToolResult, *composio.Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e prazo limite da chamada. |
| `in` | `WhoAmIParams` | Sim | Parâmetros vazios exigidos pela assinatura do método (WhoAmIParams). |

**Retorno:** `(ToolResult, *composio.Response, error)`. ToolResult com os dados do usuário autenticado, resposta HTTP e erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `LogID` | `string` | Identificador único da execução nos logs da Composio para depuração. |
| `Data` | `json.RawMessage` | Payload JSON bruto devolvido pela ferramenta; use Decode para converter em struct Go. |
| `SessionInfo` | `json.RawMessage` | Metadados de sessão devolvidos junto à execução, quando presentes. |

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
var params gmail.WhoAmIParams
res, _, err := client.WhoAmI(ctx, params)
if err != nil {
	return err
}
fmt.Println(res.LogID)
```

## Opções de configuração

### WithConnectedAccountID

Define o identificador padrão da conta conectada do Gmail na Composio enviado em todas as execuções do cliente.

**Quando usar:** Passe em NewClient ou NewClientFromEnv quando o cliente operar sempre sobre uma conta conectada específica.

```go
func WithConnectedAccountID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio da conta conectada na Composio (como ca_exemplo_01). |

**Retorno:** `Option`. Option para configurar o cliente na construção.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := gmail.NewClient(cc, gmail.WithConnectedAccountID("ca_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithUserID

Define o identificador padrão do usuário final na Composio enviado em cada chamada do toolkit do Gmail.

**Quando usar:** Passe em NewClient ou NewClientFromEnv em aplicações multiusuário que selecionam a conta conectada pelo usuário final.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador não vazio do usuário final registrado na Composio. |

**Retorno:** `Option`. Option aplicável na criação do cliente.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := gmail.NewClient(cc, gmail.WithUserID("usuario_exemplo_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### WithVersion

Substitui a versão padrão fixada (DefaultVersion) do toolkit do Gmail usada nas execuções da Composio.

**Quando usar:** Use quando precisar testar ou fixar uma revisão diferente do toolkit do Gmail na Composio.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | String não vazia com a versão do toolkit do Gmail desejada. |

**Retorno:** `Option`. Option que ajusta a versão do toolkit no cliente.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := gmail.NewClient(cc, gmail.WithVersion("20261216_01"))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Funções auxiliares

### NewClient

Constrói um cliente tipado do Gmail a partir de um cliente base da Composio já inicializado.

**Quando usar:** Use quando sua aplicação compartilha o mesmo *composio.Client entre vários toolkits ou injeta opções próprias de transporte.

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Cliente base *composio.Client já autenticado na plataforma Composio. |
| `opts` | `...Option` | Não | Opções funcionais opcionais como WithConnectedAccountID, WithUserID e WithVersion. |

**Retorno:** `(*Client, error)`. Ponteiro para Client pronto para uso concorrente, ou erro se base ou alguma opção for inválida.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
c, err := gmail.NewClient(
	cc,
	gmail.WithConnectedAccountID("ca_exemplo_01"),
	gmail.WithUserID("usuario_exemplo_01"),
)
if err != nil {
	return err
}
fmt.Println(c.Version())
```

### NewClientFromEnv

Cria o cliente base da Composio e o cliente do Gmail lendo as variáveis de ambiente COMPOSIO_API_KEY e COMPOSIO_GMAIL_*.

**Quando usar:** Use na inicialização rápida de servidores, workers e CLIs que recebem credenciais e conta conectada pelo ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções funcionais opcionais que prevalecem sobre os valores lidos das variáveis de ambiente. |

**Retorno:** `(*Client, error)`. Ponteiro para Client configurado, ou erro se faltarem credenciais obrigatórias ou alguma opção falhar.

**Erros para tratar:**

- `ErrProviderAPI`: A API do Gmail recusou a operação (como permissão insuficiente 403, cota excedida 429 ou identificador inexistente 404). Extraia *ProviderError com errors.As para inspecionar Status, Code, Message e LogID antes de decidir o próximo passo.
- `composio.ErrToolExecution`: A plataforma Composio rejeitou a execução antes ou fora da API do Gmail, por conta conectada ausente, validação de parâmetros ou configuração de autenticação inválida. Confira ToolExecutionError.Message e LogID e corrija a conta ou os dados enviados.
- `composio.ErrUnauthorized`: A chave de API da Composio está ausente, expirada ou inválida (HTTP 401). Revise COMPOSIO_API_KEY ou a opção passada ao cliente base da Composio.
- `composio.ErrRateLimited`: O limite de requisições da Composio foi atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `composio.ErrServer`: A plataforma Composio retornou erro interno temporário (HTTP 5xx). Leituras podem ser repetidas com espera gradual; em envios, alterações ou exclusões, confira o estado da caixa postal antes de reenviar.
- `composio.ErrWriteResponseUnreadable`: A operação de escrita foi aceita com HTTP 2xx, mas o corpo da resposta não pôde ser lido. Verifique no Gmail se a ação já foi concluída antes de repetir para evitar duplicidades.

**Exemplo:**

```go
c, err := gmail.NewClientFromEnv(gmail.WithVersion(gmail.DefaultVersion))
if err != nil {
	return err
}
fmt.Println(c.Version())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultVersion` | `"20261216_01"` | Versão fixada do toolkit do Gmail na Composio (20261216_01) aplicada automaticamente por NewClient quando WithVersion não é informada. |
| `MaxAttachmentsBytes` | `-` | Limite total de 20 MiB para a soma dos arquivos anexados em SendMessage, ReplyThread e ComposeDraft antes da codificação base64. |
| `SlugBatchDeleteMessages` | `"GMAIL_BATCH_DELETE_MESSAGES"` | Identificador GMAIL_BATCH_DELETE_MESSAGES da ferramenta que exclui várias mensagens de uma só vez de forma definitiva. |
| `SlugBatchModifyMessages` | `"GMAIL_BATCH_MODIFY_MESSAGES"` | Identificador GMAIL_BATCH_MODIFY_MESSAGES da ferramenta que adiciona ou remove marcadores em lote em várias mensagens. |
| `SlugCreateDraft` | `"GMAIL_CREATE_EMAIL_DRAFT"` | Identificador GMAIL_CREATE_EMAIL_DRAFT da ferramenta que grava um novo rascunho na caixa do usuário. |
| `SlugCreateFilter` | `"GMAIL_CREATE_FILTER"` | Identificador GMAIL_CREATE_FILTER da ferramenta que cadastra uma regra automática de filtragem de mensagens. |
| `SlugCreateLabel` | `"GMAIL_CREATE_LABEL"` | Identificador GMAIL_CREATE_LABEL da ferramenta que cria um marcador personalizado na conta. |
| `SlugDeleteDraft` | `"GMAIL_DELETE_DRAFT"` | Identificador GMAIL_DELETE_DRAFT da ferramenta que apaga um rascunho existente permanentemente. |
| `SlugDeleteFilter` | `"GMAIL_DELETE_FILTER"` | Identificador GMAIL_DELETE_FILTER da ferramenta que remove um filtro configurado na conta. |
| `SlugDeleteLabel` | `"GMAIL_DELETE_LABEL"` | Identificador GMAIL_DELETE_LABEL da ferramenta que exclui permanentemente um marcador criado pelo usuário. |
| `SlugDeleteMessage` | `"GMAIL_DELETE_MESSAGE"` | Identificador GMAIL_DELETE_MESSAGE da ferramenta que apaga uma única mensagem sem passar pela lixeira. |
| `SlugDeleteThread` | `"GMAIL_DELETE_THREAD"` | Identificador GMAIL_DELETE_THREAD da ferramenta que apaga definitivamente toda uma conversa e suas mensagens. |
| `SlugFetchEmails` | `"GMAIL_FETCH_EMAILS"` | Identificador GMAIL_FETCH_EMAILS da ferramenta principal de pesquisa e leitura de e-mails com suporte a filtros. |
| `SlugForwardMessage` | `"GMAIL_FORWARD_MESSAGE"` | Identificador GMAIL_FORWARD_MESSAGE da ferramenta que encaminha uma mensagem recebida para outros destinatários. |
| `SlugGetAttachment` | `"GMAIL_GET_ATTACHMENT"` | Identificador GMAIL_GET_ATTACHMENT da ferramenta que baixa o conteúdo ou a referência de um anexo de e-mail. |
| `SlugGetAutoForwarding` | `"GMAIL_GET_AUTO_FORWARDING"` | Identificador GMAIL_GET_AUTO_FORWARDING da ferramenta que consulta a regra de encaminhamento automático da caixa. |
| `SlugGetContacts` | `"GMAIL_GET_CONTACTS"` | Identificador GMAIL_GET_CONTACTS da ferramenta que lista contatos salvos e contatos sugeridos da conta Google. |
| `SlugGetDraft` | `"GMAIL_GET_DRAFT"` | Identificador GMAIL_GET_DRAFT da ferramenta que busca os detalhes e o conteúdo de um rascunho específico. |
| `SlugGetFilter` | `"GMAIL_GET_FILTER"` | Identificador GMAIL_GET_FILTER da ferramenta que consulta os critérios e ações de um filtro pelo identificador. |
| `SlugGetIMAPSettings` | `"GMAIL_SETTINGS_GET_IMAP"` | Identificador GMAIL_SETTINGS_GET_IMAP da ferramenta que retorna as preferências atuais de acesso IMAP. |
| `SlugGetLabel` | `"GMAIL_GET_LABEL"` | Identificador GMAIL_GET_LABEL da ferramenta que recupera nome, cores, visibilidade e contadores de um marcador. |
| `SlugGetLanguageSettings` | `"GMAIL_GET_LANGUAGE_SETTINGS"` | Identificador GMAIL_GET_LANGUAGE_SETTINGS da ferramenta que consulta o idioma de exibição configurado no Gmail. |
| `SlugGetMessage` | `"GMAIL_FETCH_MESSAGE_BY_MESSAGE_ID"` | Identificador GMAIL_FETCH_MESSAGE_BY_MESSAGE_ID da ferramenta que busca uma mensagem específica pelo ID. |
| `SlugGetPOPSettings` | `"GMAIL_SETTINGS_GET_POP"` | Identificador GMAIL_SETTINGS_GET_POP da ferramenta que lê as configurações de acesso via protocolo POP. |
| `SlugGetPeople` | `"GMAIL_GET_PEOPLE"` | Identificador GMAIL_GET_PEOPLE da ferramenta que consulta perfis de pessoas e contatos recentes na conta. |
| `SlugGetProfile` | `"GMAIL_GET_PROFILE"` | Identificador GMAIL_GET_PROFILE da ferramenta que retorna endereço, histórico e totais da caixa postal autenticada. |
| `SlugGetSendAs` | `"GMAIL_SETTINGS_SEND_AS_GET"` | Identificador GMAIL_SETTINGS_SEND_AS_GET da ferramenta que consulta um endereço alternativo de envio configurado. |
| `SlugGetThread` | `"GMAIL_FETCH_MESSAGE_BY_THREAD_ID"` | Identificador GMAIL_FETCH_MESSAGE_BY_THREAD_ID da ferramenta que traz todas as mensagens de uma conversa pelo ID. |
| `SlugGetVacationSettings` | `"GMAIL_GET_VACATION_SETTINGS"` | Identificador GMAIL_GET_VACATION_SETTINGS da ferramenta que verifica a resposta automática de férias da conta. |
| `SlugImportMessage` | `"GMAIL_IMPORT_MESSAGE"` | Identificador GMAIL_IMPORT_MESSAGE da ferramenta que importa uma mensagem RFC 2822 aplicando filtros e classificação de spam. |
| `SlugInsertMessage` | `"GMAIL_INSERT_MESSAGE"` | Identificador GMAIL_INSERT_MESSAGE da ferramenta que grava diretamente uma mensagem RFC 2822 na caixa sem passar pelos filtros de entrega. |
| `SlugListCSEIdentities` | `"GMAIL_LIST_CSE_IDENTITIES"` | Identificador GMAIL_LIST_CSE_IDENTITIES da ferramenta que lista identidades de criptografia do lado do cliente (CSE). |
| `SlugListCSEKeypairs` | `"GMAIL_LIST_CSE_KEYPAIRS"` | Identificador GMAIL_LIST_CSE_KEYPAIRS da ferramenta que lista pares de chaves configurados para criptografia CSE. |
| `SlugListDrafts` | `"GMAIL_LIST_DRAFTS"` | Identificador GMAIL_LIST_DRAFTS da ferramenta que retorna os rascunhos armazenados na caixa postal. |
| `SlugListFilters` | `"GMAIL_LIST_FILTERS"` | Identificador GMAIL_LIST_FILTERS da ferramenta que enumera todas as regras de filtro ativas na conta. |
| `SlugListForwardingAddresses` | `"GMAIL_LIST_FORWARDING_ADDRESSES"` | Identificador GMAIL_LIST_FORWARDING_ADDRESSES da ferramenta que lista endereços cadastrados para encaminhamento automático. |
| `SlugListHistory` | `"GMAIL_LIST_HISTORY"` | Identificador GMAIL_LIST_HISTORY da ferramenta que devolve alterações incrementais ocorridas após um ponto do histórico. |
| `SlugListLabels` | `"GMAIL_LIST_LABELS"` | Identificador GMAIL_LIST_LABELS da ferramenta que traz todos os marcadores do sistema e do usuário. |
| `SlugListMessages` | `"GMAIL_LIST_MESSAGES"` | Identificador GMAIL_LIST_MESSAGES da ferramenta legada de listagem de mensagens, substituída por GMAIL_FETCH_EMAILS. |
| `SlugListSMIMEInfo` | `"GMAIL_LIST_SMIME_INFO"` | Identificador GMAIL_LIST_SMIME_INFO da ferramenta que consulta certificados S/MIME associados a um remetente. |
| `SlugListSendAs` | `"GMAIL_LIST_SEND_AS"` | Identificador GMAIL_LIST_SEND_AS da ferramenta que lista todos os endereços de envio configurados na conta. |
| `SlugListThreads` | `"GMAIL_LIST_THREADS"` | Identificador GMAIL_LIST_THREADS da ferramenta que pagina conversas da caixa conforme uma consulta. |
| `SlugModifyMessageLabels` | `"GMAIL_ADD_LABEL_TO_EMAIL"` | Identificador GMAIL_ADD_LABEL_TO_EMAIL da ferramenta que inclui ou retira marcadores de uma única mensagem. |
| `SlugModifyThreadLabels` | `"GMAIL_MODIFY_THREAD_LABELS"` | Identificador GMAIL_MODIFY_THREAD_LABELS da ferramenta que altera marcadores em todas as mensagens de uma conversa. |
| `SlugMoveThreadToTrash` | `"GMAIL_MOVE_THREAD_TO_TRASH"` | Identificador GMAIL_MOVE_THREAD_TO_TRASH da ferramenta que envia uma conversa inteira para a lixeira. |
| `SlugMoveToTrash` | `"GMAIL_MOVE_TO_TRASH"` | Identificador GMAIL_MOVE_TO_TRASH da ferramenta que move uma única mensagem para a lixeira. |
| `SlugPatchLabel` | `"GMAIL_PATCH_LABEL"` | Identificador GMAIL_PATCH_LABEL da ferramenta que altera parcialmente atributos de um marcador existente. |
| `SlugPatchSendAs` | `"GMAIL_PATCH_SEND_AS"` | Identificador GMAIL_PATCH_SEND_AS da ferramenta que modifica apenas os campos informados de um endereço de envio. |
| `SlugRemoveLabel` | `"GMAIL_REMOVE_LABEL"` | Identificador GMAIL_REMOVE_LABEL da ferramenta descontinuada para remoção permanente de marcador, substituída por GMAIL_DELETE_LABEL. |
| `SlugReplyToThread` | `"GMAIL_REPLY_TO_THREAD"` | Identificador GMAIL_REPLY_TO_THREAD da ferramenta que envia uma resposta vinculada a uma conversa existente. |
| `SlugSearchPeople` | `"GMAIL_SEARCH_PEOPLE"` | Identificador GMAIL_SEARCH_PEOPLE da ferramenta que pesquisa contatos por nome, e-mail, telefone ou organização. |
| `SlugSendDraft` | `"GMAIL_SEND_DRAFT"` | Identificador GMAIL_SEND_DRAFT da ferramenta que dispara imediatamente um rascunho salvo aos destinatários. |
| `SlugSendEmail` | `"GMAIL_SEND_EMAIL"` | Identificador GMAIL_SEND_EMAIL da ferramenta que envia uma nova mensagem de e-mail diretamente pela conta. |
| `SlugStopWatch` | `"GMAIL_STOP_WATCH"` | Identificador GMAIL_STOP_WATCH da ferramenta que interrompe notificações push ativas da caixa postal. |
| `SlugUntrashMessage` | `"GMAIL_UNTRASH_MESSAGE"` | Identificador GMAIL_UNTRASH_MESSAGE da ferramenta que tira uma mensagem específica da lixeira. |
| `SlugUntrashThread` | `"GMAIL_UNTRASH_THREAD"` | Identificador GMAIL_UNTRASH_THREAD da ferramenta que restaura uma conversa inteira que estava na lixeira. |
| `SlugUpdateContact` | `"GMAIL_UPDATE_CONTACT"` | Identificador GMAIL_UPDATE_CONTACT da ferramenta que atualiza campos de um contato salvo no Google Contatos. |
| `SlugUpdateDraft` | `"GMAIL_UPDATE_DRAFT"` | Identificador GMAIL_UPDATE_DRAFT da ferramenta que substitui conteúdo, destinatários ou anexos de um rascunho. |
| `SlugUpdateIMAPSettings` | `"GMAIL_UPDATE_IMAP_SETTINGS"` | Identificador GMAIL_UPDATE_IMAP_SETTINGS da ferramenta que grava novas preferências de acesso IMAP. |
| `SlugUpdateLabel` | `"GMAIL_UPDATE_LABEL"` | Identificador GMAIL_UPDATE_LABEL da ferramenta que atualiza nome, cores e visibilidade de um marcador. |
| `SlugUpdateLanguageSettings` | `"GMAIL_UPDATE_LANGUAGE_SETTINGS"` | Identificador GMAIL_UPDATE_LANGUAGE_SETTINGS da ferramenta que altera o idioma de interface do Gmail. |
| `SlugUpdatePOPSettings` | `"GMAIL_UPDATE_POP_SETTINGS"` | Identificador GMAIL_UPDATE_POP_SETTINGS da ferramenta que ajusta a janela e o comportamento de download via POP. |
| `SlugUpdateSendAs` | `"GMAIL_UPDATE_SEND_AS"` | Identificador GMAIL_UPDATE_SEND_AS da ferramenta que redefine os dados de um endereço alternativo de envio. |
| `SlugUpdateVacationSettings` | `"GMAIL_UPDATE_VACATION_SETTINGS"` | Identificador GMAIL_UPDATE_VACATION_SETTINGS da ferramenta que ativa, edita ou desliga a resposta automática de férias. |
| `SlugWhoAmI` | `"GMAIL_WHO_AM_I"` | Identificador GMAIL_WHO_AM_I da ferramenta que identifica o usuário autenticado na conta conectada do Gmail. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrAttachmentContentMissing` | A resposta da ferramenta de anexo veio sem bytes inline e sem referência de arquivo ou URL de download. Inspecione Raw e LogID no resultado retornado e confira se o anexo ainda existe na mensagem. |
| `ErrAttachmentsTooLarge` | A soma dos tamanhos brutos dos anexos ultrapassou o limite de 20 MiB (MaxAttachmentsBytes), e nenhum arquivo foi enviado. Reduza ou divida os arquivos antes de chamar novamente. |
| `ErrDraftResultUncertain` | A criação do rascunho retornou sucesso, mas sem identificador de rascunho na resposta. Inspecione Raw e LogID e liste os rascunhos da conta antes de criar outro para evitar duplicatas. |
| `ErrProviderAPI` | A execução falhou por erro originado na API do Gmail, como cota excedida, escopo ausente ou recurso inexistente. Use errors.As com *ProviderError para ler Status, Code, Message e LogID e tratar o motivo. |
| `ErrSendResultUncertain` | O envio do e-mail ou da resposta retornou sucesso sem informar o identificador da mensagem. O e-mail pode já ter sido entregue; consulte a pasta Enviados e o campo Raw antes de tentar novamente. |
| `ErrUnrecognizedResponse` | O atalho recebeu sucesso da Composio, mas o JSON retornado não segue nenhum formato esperado ou contém um item inválido. Inspecione Raw e LogID para analisar o retorno original ou chame o método de baixo nível. |

