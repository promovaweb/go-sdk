# Referência de métodos do YouTube (Composio) SDK para Go

SDK da Promovaweb para você integrar o YouTube pelo Composio no seu sistema desenvolvido em Go.

## Sumário

- [Client](methods/client.md)
  - [`Client.AddVideoToPlaylist`](methods/client.md#clientaddvideotoplaylist): Insere um vídeo em uma lista de reprodução existente do canal, na posição escolhida ou ao final da lista. Quem tem acesso à lista de reprodução passa a ver o vídeo na nova ordem, conforme a visibilidade configurada (pública, não listada ou privada). A escrita não é repetida automaticamente em caso de falha de leitura da resposta.
  - [`Client.BatchGetVideoStats`](methods/client.md#clientbatchgetvideostats): Consulta em uma única chamada as estatísticas de até 50 vídeos do YouTube, trazendo os blocos de dados solicitados para cada identificador informado.
  - [`Client.BindLiveBroadcast`](methods/client.md#clientbindlivebroadcast): Associa uma transmissão ao vivo agendada a um fluxo de vídeo configurado, ou remove esse vínculo quando nenhum fluxo é informado. O público só vê a alteração quando a transmissão está visível (pública ou não listada).
  - [`Client.CreateAbuseReport`](methods/client.md#clientcreateabusereport): Envia uma denúncia de abuso ao YouTube sobre um conteúdo ou entidade, registrando o motivo e a descrição do ocorrido. O envio é definitivo e vai direto para a análise da equipe do YouTube, sem aparecer publicamente no canal.
  - [`Client.CreateAnalyticsGroup`](methods/client.md#clientcreateanalyticsgroup): Cria um grupo personalizado no relatórios de desempenho do YouTube para reunir vídeos, listas de reprodução ou canais sob um mesmo nome. O grupo fica visível apenas para quem tem acesso interno aos relatórios do canal.
  - [`Client.CreateAnalyticsGroupItem`](methods/client.md#clientcreateanalyticsgroupitem): Adiciona um vídeo, lista de reprodução ou canal a um grupo já criado no relatórios de desempenho do YouTube. A inclusão afeta somente a organização interna dos relatórios da equipe.
  - [`Client.CreateChannelSection`](methods/client.md#clientcreatechannelsection): Cria uma nova prateleira na página inicial do canal, definindo tipo, título, posição e listas de reprodução ou canais exibidos. Assim que salva, a seção passa a aparecer para todos os visitantes da página do canal.
  - [`Client.CreateComment`](methods/client.md#clientcreatecomment): Publica um novo comentário de primeiro nível em um vídeo do YouTube usando a conta conectada. O comentário fica visível de imediato para quem acessa o vídeo e a publicação não pode ser desfeita automaticamente.
  - [`Client.CreateCommentReply`](methods/client.md#clientcreatecommentreply): Publica uma resposta vinculada a um comentário já existente em um vídeo. A resposta aparece publicamente na conversa para qualquer pessoa que visualize o vídeo e não é desfeita de forma automática.
  - [`Client.CreateLiveBroadcast`](methods/client.md#clientcreatelivebroadcast): Agenda uma nova transmissão ao vivo no canal, definindo título, horário previsto, visibilidade (pública, não listada ou privada) e opções como gravação automática e controles de avanço. Transmissões públicas aparecem no canal como próximas lives; não listadas ficam acessíveis apenas por link e privadas somente para a equipe autorizada.
  - [`Client.CreateLiveChatBan`](methods/client.md#clientcreatelivechatban): Aplica um banimento temporário ou permanente a um participante no bate-papo de uma transmissão ao vivo. O participante bloqueado perde de imediato a permissão de enviar mensagens naquele bate-papo; a operação não é revertida automaticamente.
  - [`Client.CreateLiveChatMessage`](methods/client.md#clientcreatelivechatmessage): Envia uma mensagem de texto ou enquete para o bate-papo de uma transmissão ao vivo em andamento. Todos os espectadores conectados na transmissão veem a mensagem imediatamente, sem desfazer automático.
  - [`Client.CreateLiveChatModerator`](methods/client.md#clientcreatelivechatmoderator): Adiciona um canal do YouTube como moderador padrão do bate-papo de uma transmissão ao vivo. A pessoa indicada passa a ter permissão para apagar mensagens e banir participantes durante a live.
  - [`Client.CreateLiveStream`](methods/client.md#clientcreatelivestream): Cria um fluxo de envio de vídeo no YouTube com resolução, taxa de quadros e protocolo definidos, pronto para receber o sinal do codificador. A configuração fica restrita ao painel do canal, mas a resposta pode trazer a chave de transmissão e o endereço de envio: trate esses dados como segredo e nunca registre o retorno bruto em logs.
  - [`Client.CreatePlaylist`](methods/client.md#clientcreateplaylist): Cria uma nova lista de reprodução no canal com título, descrição e visibilidade (pública, não listada ou privada). Listas de reprodução públicas aparecem na aba do canal e nas buscas; não listadas abrem só para quem tem o link e privadas ficam visíveis apenas para a conta.
  - [`Client.CreatePlaylistImage`](methods/client.md#clientcreateplaylistimage): Envia uma imagem quadrada (proporção 1:1, até 50 MiB) para ilustrar uma lista de reprodução existente. Quem acessa a lista de reprodução passa a ver a nova imagem de capa conforme a visibilidade configurada na lista.
  - [`Client.CreatePost`](methods/client.md#clientcreatepost): Publica uma postagem na aba Comunidade do canal de forma pública e imediata para todos os inscritos e visitantes. Recurso restrito a projetos do Google Cloud aprovados no programa piloto de postagens do YouTube e sem desfazer automático.
  - [`Client.CreateReportingJob`](methods/client.md#clientcreatereportingjob): Cria uma tarefa agendada na API de Relatórios do YouTube para gerar arquivos periódicos em massa de um tipo de relatório escolhido. A tarefa é de uso interno da equipe de dados e não altera nada visível ao público.
  - [`Client.CreateTestItem`](methods/client.md#clientcreatetestitem): Cria um item de teste no recurso de validação da API do YouTube, sem publicar conteúdo nem alterar dados visíveis do canal.
  - [`Client.CreateThirdPartyLink`](methods/client.md#clientcreatethirdpartylink): Cria um vínculo entre o canal do YouTube e uma conta ou serviço parceiro externo usando o token de vinculação informado. O vínculo fica associado à conta do canal para integrações autorizadas.
  - [`Client.DeleteAnalyticsGroup`](methods/client.md#clientdeleteanalyticsgroup): Exclui permanentemente um grupo do relatórios de desempenho do YouTube. Os vídeos, listas de reprodução e métricas históricas do canal continuam intactos; apenas o agrupamento salvo desaparece dos relatórios, sem possibilidade de desfazer.
  - [`Client.DeleteAnalyticsGroupItem`](methods/client.md#clientdeleteanalyticsgroupitem): Remove definitivamente um item de um grupo do relatórios de desempenho do YouTube usando o identificador próprio do item no grupo (e não o identificador do vídeo). O vídeo segue publicado normalmente; apenas sai daquele agrupamento de métricas.
  - [`Client.DeleteCaptionTrack`](methods/client.md#clientdeletecaptiontrack): Apaga permanentemente uma faixa de legenda de um vídeo do YouTube, exigindo confirmação explícita na chamada. Os espectadores deixam de ver esse idioma nas opções de legenda do vídeo e o arquivo não pode ser recuperado depois.
  - [`Client.DeleteChannelSection`](methods/client.md#clientdeletechannelsection): Remove definitivamente uma prateleira da página inicial do canal. Os vídeos e listas de reprodução exibidos nela continuam existindo no canal, mas a seção some da página principal para todos os visitantes e precisa ser recriada caso volte a ser necessária.
  - [`Client.DeleteComment`](methods/client.md#clientdeletecomment): Exclui permanentemente um comentário ou resposta de um vídeo do YouTube. O texto desaparece de imediato para todos os visitantes e não há como restaurá-lo após a exclusão.
  - [`Client.DeleteLiveBroadcast`](methods/client.md#clientdeletelivebroadcast): Exclui permanentemente uma transmissão ao vivo agendada ou encerrada do canal.
  - [`Client.DeleteLiveChatBan`](methods/client.md#clientdeletelivechatban): Retira um banimento permanente aplicado a um participante no bate-papo de uma transmissão ao vivo.
  - [`Client.DeleteLiveChatMessage`](methods/client.md#clientdeletelivechatmessage): Apaga uma mensagem específica enviada no bate-papo de uma transmissão ao vivo.
  - [`Client.DeleteLiveChatModerator`](methods/client.md#clientdeletelivechatmoderator): Remove a permissão de moderação de um usuário no bate-papo ao vivo do canal.
  - [`Client.DeleteLiveStream`](methods/client.md#clientdeletelivestream): Exclui uma configuração de fluxo de vídeo usada para enviar sinal de transmissão ao vivo ao YouTube.
  - [`Client.DeletePlaylist`](methods/client.md#clientdeleteplaylist): Apaga uma lista de reprodução inteira do canal sem remover os vídeos individuais que estavam nela.
  - [`Client.DeletePlaylistImage`](methods/client.md#clientdeleteplaylistimage): Remove uma imagem personalizada associada a uma lista de reprodução do canal.
  - [`Client.DeletePlaylistItem`](methods/client.md#clientdeleteplaylistitem): Retira um vídeo de uma lista de reprodução mantendo o vídeo publicado no canal.
  - [`Client.DeletePost`](methods/client.md#clientdeletepost): Apaga permanentemente uma publicação da aba de posts do canal.
  - [`Client.DeleteReportingJob`](methods/client.md#clientdeletereportingjob): Encerra e remove uma tarefa agendada de geração de relatórios em lote do YouTube.
  - [`Client.DeleteThirdPartyLink`](methods/client.md#clientdeletethirdpartylink): Remove um vínculo de parceiro externo associado ao canal no YouTube.
  - [`Client.DeleteVideo`](methods/client.md#clientdeletevideo): Exclui definitivamente um vídeo do canal no YouTube.
  - [`Client.DownloadReportingMedia`](methods/client.md#clientdownloadreportingmedia): Baixa o arquivo de dados gerado por uma tarefa de relatórios em lote do YouTube.
  - [`Client.GetChannelActivities`](methods/client.md#clientgetchannelactivities): Lista o histórico recente de atividades públicas de um canal, como envios de vídeos e atualizações de listas de reprodução.
  - [`Client.GetChannelIDByHandle`](methods/client.md#clientgetchannelidbyhandle): Descobre o identificador interno de um canal a partir do seu arroba público no YouTube.
  - [`Client.GetChannelStatistics`](methods/client.md#clientgetchannelstatistics): Consulta números de desempenho e informações básicas de um canal, como inscritos, visualizações e quantidade de vídeos.
  - [`Client.GetJobReport`](methods/client.md#clientgetjobreport): Busca os detalhes de um relatório específico gerado por uma tarefa de relatórios em lote.
  - [`Client.GetPlaylistsByID`](methods/client.md#clientgetplaylistsbyid): Recupera título, descrição, miniaturas e status de uma ou mais listas de reprodução a partir dos seus identificadores.
  - [`Client.GetReportingJob`](methods/client.md#clientgetreportingjob): Consulta a configuração de uma tarefa agendada de relatórios em lote do YouTube.
  - [`Client.GetVideoDetailsBatch`](methods/client.md#clientgetvideodetailsbatch): Consulta em lote os metadados, duração e estatísticas de vários vídeos em uma única chamada.
  - [`Client.GetVideoRating`](methods/client.md#clientgetvideorating): Verifica se a conta autenticada marcou gostei, não gostei ou nenhuma avaliação em um ou mais vídeos.
  - [`Client.GetVideoTrainability`](methods/client.md#clientgetvideotrainability): Consulta se um vídeo permite ou restringe o uso do seu conteúdo para treinamento de modelos por terceiros.
  - [`Client.InsertLiveBroadcastCuepoint`](methods/client.md#clientinsertlivebroadcastcuepoint): Insere um ponto de intervalo comercial durante uma transmissão ao vivo que já está no ar.
  - [`Client.ListAnalyticsGroupItems`](methods/client.md#clientlistanalyticsgroupitems): Lista os vídeos, listas de reprodução ou canais que fazem parte de um grupo criado no relatórios de desempenho do YouTube.
  - [`Client.ListAnalyticsGroups`](methods/client.md#clientlistanalyticsgroups): Lista os grupos personalizados de vídeos, listas de reprodução ou canais configurados no relatórios de desempenho do YouTube.
  - [`Client.ListCaptionTracks`](methods/client.md#clientlistcaptiontracks): Lista as faixas de legenda disponíveis em um vídeo do YouTube.
  - [`Client.ListChannelMembers`](methods/client.md#clientlistchannelmembers): Consulta a lista de membros pagantes ativos no Clube dos Canais.
  - [`Client.ListChannelSections`](methods/client.md#clientlistchannelsections): Obtém as prateleiras e seções configuradas na página inicial de um canal.
  - [`Client.ListChannelVideos`](methods/client.md#clientlistchannelvideos): Lista os vídeos publicados em um canal do YouTube com suporte a paginação.
  - [`Client.ListChannels`](methods/client.md#clientlistchannels): Busca informações detalhadas de um ou mais canais por identificador, arroba, usuário ou conta conectada.
  - [`Client.ListCommentReplies`](methods/client.md#clientlistcommentreplies): Recupera as respostas enviadas em um comentário principal ou busca comentários específicos por identificador.
  - [`Client.ListCommentThreads`](methods/client.md#clientlistcommentthreads): Lista conversas de comentários de um vídeo ou canal com filtros de busca, ordenação e moderação.
  - [`Client.ListCommentThreadsLegacy`](methods/client.md#clientlistcommentthreadslegacy): Lista conversas de comentários usando a ação antiga mantida apenas por compatibilidade.
  - [`Client.ListComments`](methods/client.md#clientlistcomments): Percorre automaticamente uma ou mais páginas de comentários de um vídeo ou canal e devolve os itens já normalizados.
  - [`Client.ListI18nLanguages`](methods/client.md#clientlisti18nlanguages): Lista os idiomas suportados pelo YouTube para exibição de textos e metadados localizados.
  - [`Client.ListI18nRegions`](methods/client.md#clientlisti18nregions): Lista os países e regiões reconhecidos pelo YouTube.
  - [`Client.ListJobReports`](methods/client.md#clientlistjobreports): Lista os relatórios gerados por uma tarefa de exportação de métricas do YouTube.
  - [`Client.ListLiveBroadcasts`](methods/client.md#clientlistlivebroadcasts): Lista as transmissões ao vivo associadas ao canal autenticado ou a identificadores específicos.
  - [`Client.ListLiveChatMessages`](methods/client.md#clientlistlivechatmessages): Lê as mensagens enviadas no bate-papo de uma transmissão ao vivo.
  - [`Client.ListLiveChatModerators`](methods/client.md#clientlistlivechatmoderators): Lista os moderadores autorizados no bate-papo de uma transmissão ao vivo.
  - [`Client.ListLiveStreams`](methods/client.md#clientlistlivestreams): Lista os fluxos de vídeo configurados para receber sinal de transmissões ao vivo.
  - [`Client.ListMembershipLevels`](methods/client.md#clientlistmembershiplevels): Lista os níveis de assinatura oferecidos no Clube dos Canais da conta autenticada.
  - [`Client.ListMostPopularVideos`](methods/client.md#clientlistmostpopularvideos): Consulta os vídeos mais populares do YouTube, com filtro opcional por país e categoria.
  - [`Client.ListPlaylistImages`](methods/client.md#clientlistplaylistimages): Lista as imagens de capa vinculadas a uma lista de reprodução do YouTube.
  - [`Client.ListPlaylistItems`](methods/client.md#clientlistplaylistitems): Lista os vídeos contidos em uma lista de reprodução do YouTube.
  - [`Client.ListPosts`](methods/client.md#clientlistposts): Lista publicações da aba Comunidade de um canal ou busca postagens por identificador.
  - [`Client.ListRatedVideos`](methods/client.md#clientlistratedvideos): Lista os vídeos que a conta autenticada avaliou com gostei ou não gostei.
  - [`Client.ListReportTypes`](methods/client.md#clientlistreporttypes): Lista os tipos de relatório disponíveis para agendamento na API de relatórios do YouTube.
  - [`Client.ListReportingJobs`](methods/client.md#clientlistreportingjobs): Lista as tarefas de geração periódica de relatórios cadastradas na conta.
  - [`Client.ListSuperChatEvents`](methods/client.md#clientlistsuperchatevents): Lista os envios pagos de mensagens destacadas pagas recebidos pelo canal durante transmissões ao vivo.
  - [`Client.ListThirdPartyLinks`](methods/client.md#clientlistthirdpartylinks): Lista os vínculos externos associados ao canal no YouTube, como integrações de parceiros e contas conectadas.
  - [`Client.ListUserPlaylists`](methods/client.md#clientlistuserplaylists): Lista as listas de reprodução criadas pelo canal autenticado, com suporte a paginação e limite de itens por página.
  - [`Client.ListUserSubscriptions`](methods/client.md#clientlistusersubscriptions): Lista os canais nos quais a conta conectada está inscrita, retornando os registros em páginas.
  - [`Client.ListVideoAbuseReportReasons`](methods/client.md#clientlistvideoabusereportreasons): Consulta a tabela oficial de motivos de denúncia de abuso disponíveis no YouTube, localizada no idioma solicitado.
  - [`Client.ListVideoCategories`](methods/client.md#clientlistvideocategories): Lista as categorias de vídeo disponíveis no YouTube para uma região ou para identificadores específicos.
  - [`Client.LoadCaptions`](methods/client.md#clientloadcaptions): Baixa o conteúdo de uma faixa de legenda já publicada em um vídeo do YouTube, no formato de texto escolhido.
  - [`Client.MarkCommentAsSpam`](methods/client.md#clientmarkcommentasspam): Marca um ou mais comentários como spam no YouTube. Método mantido por compatibilidade e marcado como obsoleto em favor da moderação de comentários.
  - [`Client.MultipartUploadVideo`](methods/client.md#clientmultipartuploadvideo): Envia um novo vídeo para o canal junto com título, descrição, categoria, tags e visibilidade em uma única requisição.
  - [`Client.QueryAnalytics`](methods/client.md#clientqueryanalytics): Consulta relatórios de desempenho do relatórios de desempenho do YouTube por período, métricas, dimensões e filtros.
  - [`Client.RateVideo`](methods/client.md#clientratevideo): Aplica ou remove uma avaliação de gostei ou não gostei em um vídeo do YouTube pela conta conectada.
  - [`Client.ReplyComment`](methods/client.md#clientreplycomment): Publica uma resposta direta a um comentário existente no YouTube e devolve o identificador do comentário criado.
  - [`Client.ReportVideoAbuse`](methods/client.md#clientreportvideoabuse): Envia uma denúncia formal de conteúdo abusivo para um vídeo do YouTube, usando os códigos oficiais de motivo.
  - [`Client.Search`](methods/client.md#clientsearch): Pesquisa vídeos, canais e listas de reprodução no YouTube com filtros por termo, canal, período, duração, região e idioma.
  - [`Client.SetChannelWatermark`](methods/client.md#clientsetchannelwatermark): Define a imagem de marca d'água exibida nos vídeos do canal e configura o momento em que ela aparece.
  - [`Client.SetCommentModerationStatus`](methods/client.md#clientsetcommentmoderationstatus): Altera o estado de moderação de um ou mais comentários no canal, podendo aprovar, reter para análise, rejeitar ou banir o autor.
  - [`Client.SetThumbnail`](methods/client.md#clientsetthumbnail): Atualiza a miniatura personalizada de um vídeo a partir de uma imagem pública em HTTPS e devolve os dados confirmados.
  - [`Client.StreamLiveChatMessages`](methods/client.md#clientstreamlivechatmessages): Coleta lotes de mensagens do bate-papo de uma transmissão ao vivo durante uma janela de tempo configurável.
  - [`Client.SubscribeChannel`](methods/client.md#clientsubscribechannel): Inscreve a conta conectada em um canal do YouTube pelo identificador do canal.
  - [`Client.TransitionLiveBroadcast`](methods/client.md#clienttransitionlivebroadcast): Avança o estado de uma transmissão ao vivo no YouTube, como iniciar o teste, colocar no ar ou encerrar o evento.
  - [`Client.TransitionLiveChatMessage`](methods/client.md#clienttransitionlivechatmessage): Encerra uma mensagem de enquete ativa no bate-papo de uma transmissão ao vivo.
  - [`Client.UnsetChannelWatermark`](methods/client.md#clientunsetchannelwatermark): Remove a marca d'água configurada via API em um canal do YouTube.
  - [`Client.UnsubscribeChannel`](methods/client.md#clientunsubscribechannel): Cancela uma inscrição existente da conta conectada usando o identificador do registro de inscrição.
  - [`Client.UpdateAnalyticsGroup`](methods/client.md#clientupdateanalyticsgroup): Atualiza os metadados, como o título, de um grupo personalizado no relatórios de desempenho do YouTube.
  - [`Client.UpdateCaption`](methods/client.md#clientupdatecaption): Atualiza propriedades de uma faixa de legenda já existente em um vídeo, como o estado de rascunho.
  - [`Client.UpdateChannel`](methods/client.md#clientupdatechannel): Atualiza configurações de identidade visual, traduções e promoção de um canal no YouTube.
  - [`Client.UpdateChannelSection`](methods/client.md#clientupdatechannelsection): Altera os dados de uma seção já existente na página inicial do canal.
  - [`Client.UpdateComment`](methods/client.md#clientupdatecomment): Edita o texto de um comentário publicado em um vídeo ou canal.
  - [`Client.UpdateLiveBroadcast`](methods/client.md#clientupdatelivebroadcast): Atualiza título, agenda, privacidade e opções de reprodução de uma transmissão ao vivo do canal.
  - [`Client.UpdateLiveStream`](methods/client.md#clientupdatelivestream): Atualiza as informações descritivas de um fluxo de entrada de transmissão ao vivo.
  - [`Client.UpdatePlaylist`](methods/client.md#clientupdateplaylist): Modifica título, descrição ou visibilidade de uma lista de reprodução do canal.
  - [`Client.UpdatePlaylistImage`](methods/client.md#clientupdateplaylistimage): Substitui uma imagem personalizada já vinculada a uma lista de reprodução.
  - [`Client.UpdatePlaylistItem`](methods/client.md#clientupdateplaylistitem): Altera a posição ou as notas de um vídeo dentro de uma lista de reprodução.
  - [`Client.UpdatePost`](methods/client.md#clientupdatepost): Edita o texto de uma publicação na aba de postagens do canal.
  - [`Client.UpdateThirdPartyLink`](methods/client.md#clientupdatethirdpartylink): Atualiza os dados ou o estado de um vínculo entre o canal e uma conta externa.
  - [`Client.UpdateThumbnail`](methods/client.md#clientupdatethumbnail): Define uma nova miniatura para um vídeo a partir de um endereço público de imagem.
  - [`Client.UpdateVideo`](methods/client.md#clientupdatevideo): Atualiza título, descrição, tags, categoria ou privacidade de um vídeo do canal.
  - [`Client.UploadCaption`](methods/client.md#clientuploadcaption): Envia um arquivo de legenda em fluxo para o armazenamento do Composio e anexa a faixa a um vídeo do canal.
  - [`Client.UploadCaptionMedia`](methods/client.md#clientuploadcaptionmedia): Substitui o arquivo de texto de uma faixa de legenda já cadastrada em um vídeo.
  - [`Client.UploadCaptionTrack`](methods/client.md#clientuploadcaptiontrack): Cria uma nova faixa de legenda em um vídeo usando um arquivo já presente no armazenamento do Composio.
  - [`Client.UploadChannelBanner`](methods/client.md#clientuploadchannelbanner): Envia uma imagem de banner para ser usada na capa do canal do YouTube.
  - [`Client.UploadPostImage`](methods/client.md#clientuploadpostimage): Envia uma imagem para acompanhar uma publicação na aba de postagens do canal.
  - [`Client.UploadVideo`](methods/client.md#clientuploadvideo): Publica um vídeo no canal a partir de um arquivo já disponível no armazenamento do Composio.
  - [`Client.UploadVideoStream`](methods/client.md#clientuploadvideostream): Transfere um vídeo em fluxo sem carregar o arquivo inteiro na memória e envia o vídeo para o canal.
  - [`Client.Version`](methods/client.md#clientversion): Informa a versão fixada do conjunto de ferramentas do YouTube configurada no cliente.
  - [`Client.VideoStats`](methods/client.md#clientvideostats): Busca métricas e dados básicos de qualquer quantidade de vídeos, dividindo automaticamente em lotes de até 50 itens.
- [Opções de configuração](#opções-de-configuração)
  - [`WithConnectedAccountID`](#withconnectedaccountid): Define o identificador padrão da conta conectada do YouTube enviado em todas as chamadas do cliente.
  - [`WithUserID`](#withuserid): Define o identificador padrão do usuário final enviado junto com cada execução de ferramenta do YouTube.
  - [`WithVersion`](#withversion): Substitui a versão padrão fixada do conjunto de ferramentas do YouTube usada pelo cliente.
- [Funções auxiliares](#funções-auxiliares)
  - [`NewClient`](#newclient): Cria um cliente do YouTube a partir de uma conexão já configurada do Composio.
  - [`NewClientFromEnv`](#newclientfromenv): Inicializa o cliente do YouTube lendo a chave do Composio e os padrões opcionais diretamente das variáveis de ambiente.
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Opções de configuração

### WithConnectedAccountID

Define o identificador padrão da conta conectada do YouTube enviado em todas as chamadas do cliente.

**Quando usar:** Fixar qual canal autenticado no Composio será usado em cada operação sem repetir a escolha a cada requisição.

```go
func WithConnectedAccountID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador da conta conectada no Composio; não pode ficar em branco. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
yt, err := youtube.NewClient(cc, youtube.WithConnectedAccountID("ca_canal_principal_01"))
if err != nil {
	return err
}
fmt.Println(yt.Version())
```

### WithUserID

Define o identificador padrão do usuário final enviado junto com cada execução de ferramenta do YouTube.

**Quando usar:** Isolar as chamadas por usuário em aplicações multiusuário que mantêm conexões separadas no Composio.

```go
func WithUserID(id string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `id` | `string` | Sim | Identificador do usuário final no Composio; não pode ser vazio. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
yt, err := youtube.NewClient(cc, youtube.WithUserID("aluno_42"))
if err != nil {
	return err
}
fmt.Println(yt.Version())
```

### WithVersion

Substitui a versão padrão fixada do conjunto de ferramentas do YouTube usada pelo cliente.

**Quando usar:** Testar ou travar o cliente em uma revisão específica das ferramentas do YouTube no Composio diferente do padrão embutido.

```go
func WithVersion(version string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `version` | `string` | Sim | Identificador da versão desejada das ferramentas do YouTube; não pode ficar vazio. |

**Retorno:** `Option`. Uma opção de configuração para passar na criação do cliente.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
yt, err := youtube.NewClient(cc, youtube.WithVersion("20261221_00"))
if err != nil {
	return err
}
fmt.Println(yt.Version())
```

## Funções auxiliares

### NewClient

Cria um cliente do YouTube a partir de uma conexão já configurada do Composio.

**Quando usar:** Reaproveitar uma conexão do Composio compartilhada entre vários serviços ou aplicar configurações explícitas de conta conectada, usuário e versão.

```go
func NewClient(base *composio.Client, opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `base` | `*composio.Client` | Não | Conexão ativa do Composio que envia as chamadas das ferramentas. |
| `opts` | `...Option` | Não | Opções opcionais para definir conta conectada, usuário padrão ou versão das ferramentas. |

**Retorno:** `(*Client, error)`. O cliente pronto para executar ações no YouTube e um erro caso a conexão base ou alguma opção seja inválida.

**Erros para tratar:**

- `Conexão base nula`: Ocorre quando a conexão do Composio passada está vazia.
- `Opção inválida`: Retornado quando alguma opção é nula ou recebe texto vazio.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
cc, err := composio.NewClientFromEnv()
if err != nil {
	return err
}
yt, err := youtube.NewClient(cc, youtube.WithConnectedAccountID("ca_exemplo_canal_01"))
if err != nil {
	return err
}
fmt.Println(yt.Version())
```

### NewClientFromEnv

Inicializa o cliente do YouTube lendo a chave do Composio e os padrões opcionais diretamente das variáveis de ambiente.

**Quando usar:** Subir serviços, automações ou ferramentas de linha de comando onde credenciais, conta conectada e versão ficam configuradas no ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções opcionais que sobrescrevem os valores lidos das variáveis de ambiente. |

**Retorno:** `(*Client, error)`. O cliente configurado do YouTube e um erro quando faltarem credenciais obrigatórias ou alguma opção falhar.

**Erros para tratar:**

- `Ambiente incompleto`: Ocorre quando a chave de API do Composio ou outra configuração obrigatória de ambiente está ausente ou inválida.
- `Opção inválida`: Retornado se uma opção explícita for nula ou receber valor em branco.
- `ErrProviderAPI`: A API do YouTube recusou a operação (como cota diária esgotada, vídeo privado ou permissão ausente no canal). Inspecione o ProviderError antes de tentar novamente.
- `composio.ErrUnauthorized`: A chave do Composio ou a conta conectada do canal no YouTube não está autorizada. Verifique a chave configurada e reconecte o canal no Composio.
- `composio.ErrRateLimited`: Limite de requisições ou cota do YouTube/Composio atingido. Aguarde o intervalo indicado em RetryAfter antes de repetir.
- `composio.ErrWriteResponseUnreadable`: A escrita foi aceita com HTTP 2xx, mas a resposta veio vazia ou ilegível. Consulte o canal, vídeo ou playlist no YouTube antes de reenviar para evitar duplicidade.
- `context.DeadlineExceeded`: A chamada ultrapassou o prazo do contexto. Aumente o timeout ou confira o estado no YouTube Studio antes de repetir uploads ou publicações.

**Exemplo:**

```go
yt, err := youtube.NewClientFromEnv(youtube.WithUserID("usuario_editor_01"))
if err != nil {
	return err
}
fmt.Println(yt.Version())
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultVersion` | `"20261221_00"` | Versão fixada por padrão do toolkit YouTube no Composio usada nas chamadas do cliente. |
| `MaxCaptionBytes` | `-` | Limite de 100 MiB aceito pelo YouTube para envio de arquivos de legenda. |
| `MaxVideoStatsBatchSize` | `50` | Quantidade máxima de 50 códigos de vídeo aceitos em uma única consulta de estatísticas. |
| `PrivacyPrivate` | `"private"` | Valor de privacidade que restringe o vídeo ao dono do canal e às contas convidadas. |
| `PrivacyPublic` | `"public"` | Valor de privacidade que torna o vídeo visível para qualquer pessoa no YouTube. |
| `PrivacyUnlisted` | `"unlisted"` | Valor de privacidade que libera o acesso ao vídeo apenas para quem tiver o link direto. |
| `SlugAddVideoToPlaylist` | `"YOUTUBE_ADD_VIDEO_TO_PLAYLIST"` | Identificador da ferramenta do Composio que adiciona um vídeo a uma playlist. |
| `SlugBatchGetVideoStats` | `"YOUTUBE_BATCH_GET_VIDEO_STATS"` | Identificador da ferramenta do Composio que busca estatísticas de vídeos em lote. |
| `SlugBindLiveBroadcast` | `"YOUTUBE_BIND_LIVE_BROADCAST"` | Identificador da ferramenta do Composio que vincula uma transmissão ao vivo a um fluxo. |
| `SlugCreateAbuseReport` | `"YOUTUBE_CREATE_ABUSE_REPORT"` | Identificador da ferramenta do Composio que registra uma denúncia de abuso. |
| `SlugCreateAnalyticsGroup` | `"YOUTUBE_CREATE_ANALYTICS_GROUP"` | Identificador da ferramenta do Composio que cria um grupo no YouTube Analytics. |
| `SlugCreateAnalyticsGroupItem` | `"YOUTUBE_CREATE_ANALYTICS_GROUP_ITEM"` | Identificador da ferramenta do Composio que inclui um recurso em um grupo de análises. |
| `SlugCreateChannelSection` | `"YOUTUBE_CREATE_CHANNEL_SECTION"` | Identificador da ferramenta do Composio que adiciona uma seção à página do canal. |
| `SlugCreateComment` | `"YOUTUBE_POST_COMMENT"` | Identificador da ferramenta do Composio que publica um comentário em um vídeo. |
| `SlugCreateCommentReply` | `"YOUTUBE_CREATE_COMMENT_REPLY"` | Identificador da ferramenta do Composio que envia uma resposta a um comentário. |
| `SlugCreateLiveBroadcast` | `"YOUTUBE_CREATE_LIVE_BROADCAST"` | Identificador da ferramenta do Composio que cria uma transmissão ao vivo. |
| `SlugCreateLiveChatBan` | `"YOUTUBE_CREATE_LIVE_CHAT_BAN"` | Identificador da ferramenta do Composio que bane um usuário no chat ao vivo. |
| `SlugCreateLiveChatMessage` | `"YOUTUBE_CREATE_LIVE_CHAT_MESSAGE"` | Identificador da ferramenta do Composio que envia mensagem ou enquete no chat ao vivo. |
| `SlugCreateLiveChatModerator` | `"YOUTUBE_CREATE_LIVE_CHAT_MODERATOR"` | Identificador da ferramenta do Composio que adiciona um moderador ao chat ao vivo. |
| `SlugCreateLiveStream` | `"YOUTUBE_CREATE_LIVE_STREAM"` | Identificador da ferramenta do Composio que cria um fluxo de entrada para live. |
| `SlugCreatePlaylist` | `"YOUTUBE_CREATE_PLAYLIST"` | Identificador da ferramenta do Composio que cria uma playlist no canal. |
| `SlugCreatePlaylistImage` | `"YOUTUBE_CREATE_PLAYLIST_IMAGE"` | Identificador da ferramenta do Composio que envia uma imagem de capa para playlist. |
| `SlugCreatePost` | `"YOUTUBE_CREATE_POST"` | Identificador da ferramenta do Composio que publica uma postagem na aba Comunidade. |
| `SlugCreateReportingJob` | `"YOUTUBE_CREATE_REPORTING_JOB"` | Identificador da ferramenta do Composio que cria uma tarefa de relatórios recorrentes. |
| `SlugCreateTestItem` | `"YOUTUBE_CREATE_TEST_ITEM"` | Identificador da ferramenta do Composio usada para criar um item de teste. |
| `SlugCreateThirdPartyLink` | `"YOUTUBE_CREATE_THIRD_PARTY_LINK"` | Identificador da ferramenta do Composio que cria um vínculo de terceiros no canal. |
| `SlugDeleteAnalyticsGroup` | `"YOUTUBE_DELETE_ANALYTICS_GROUP"` | Identificador da ferramenta do Composio que exclui um grupo do YouTube Analytics. |
| `SlugDeleteAnalyticsGroupItem` | `"YOUTUBE_DELETE_ANALYTICS_GROUP_ITEM"` | Identificador da ferramenta do Composio que remove um item de um grupo de análises. |
| `SlugDeleteCaptionTrack` | `"YOUTUBE_DELETE_CAPTION_TRACK"` | Identificador da ferramenta do Composio que apaga uma faixa de legenda. |
| `SlugDeleteChannelSection` | `"YOUTUBE_DELETE_CHANNEL_SECTION"` | Identificador da ferramenta do Composio que exclui uma seção da página do canal. |
| `SlugDeleteComment` | `"YOUTUBE_DELETE_COMMENT"` | Identificador da ferramenta do Composio que remove um comentário. |
| `SlugDeleteLiveBroadcast` | `"YOUTUBE_DELETE_LIVE_BROADCAST"` | Identificador da ferramenta do Composio que apaga uma transmissão ao vivo. |
| `SlugDeleteLiveChatBan` | `"YOUTUBE_DELETE_LIVE_CHAT_BAN"` | Identificador da ferramenta do Composio que remove um banimento do chat ao vivo. |
| `SlugDeleteLiveChatMessage` | `"YOUTUBE_DELETE_LIVE_CHAT_MESSAGE"` | Identificador da ferramenta do Composio que exclui uma mensagem do chat ao vivo. |
| `SlugDeleteLiveChatModerator` | `"YOUTUBE_DELETE_LIVE_CHAT_MODERATOR"` | Identificador da ferramenta do Composio que remove um moderador do chat ao vivo. |
| `SlugDeleteLiveStream` | `"YOUTUBE_DELETE_LIVE_STREAM"` | Identificador da ferramenta do Composio que exclui um fluxo de transmissão ao vivo. |
| `SlugDeletePlaylist` | `"YOUTUBE_DELETE_PLAYLIST"` | Identificador da ferramenta do Composio que apaga uma playlist do canal. |
| `SlugDeletePlaylistImage` | `"YOUTUBE_DELETE_PLAYLIST_IMAGE"` | Identificador da ferramenta do Composio que remove uma imagem de playlist. |
| `SlugDeletePlaylistItem` | `"YOUTUBE_DELETE_PLAYLIST_ITEM"` | Identificador da ferramenta do Composio que retira um item de uma playlist. |
| `SlugDeletePost` | `"YOUTUBE_DELETE_POST"` | Identificador da ferramenta do Composio que exclui uma postagem do canal. |
| `SlugDeleteReportingJob` | `"YOUTUBE_DELETE_REPORTING_JOB"` | Slug da ferramenta do Composio que exclui uma tarefa de relatório do YouTube. |
| `SlugDeleteThirdPartyLink` | `"YOUTUBE_DELETE_THIRD_PARTY_LINK"` | Slug da ferramenta do Composio que remove um vínculo externo associado ao canal. |
| `SlugDeleteVideo` | `"YOUTUBE_DELETE_VIDEO"` | Slug da ferramenta do Composio que exclui um vídeo do canal. |
| `SlugDownloadReportingMedia` | `"YOUTUBE_DOWNLOAD_REPORTING_MEDIA"` | Slug da ferramenta do Composio para baixar o arquivo de um relatório gerado pelo YouTube Reporting. |
| `SlugGetChannelActivities` | `"YOUTUBE_GET_CHANNEL_ACTIVITIES"` | Slug da ferramenta do Composio que consulta o histórico de atividades recentes de um canal. |
| `SlugGetChannelIDByHandle` | `"YOUTUBE_GET_CHANNEL_ID_BY_HANDLE"` | Slug da ferramenta do Composio que descobre o identificador de um canal a partir do handle. |
| `SlugGetChannelStatistics` | `"YOUTUBE_GET_CHANNEL_STATISTICS"` | Slug da ferramenta do Composio que obtém números agregados do canal, como inscritos e visualizações. |
| `SlugGetJobReport` | `"YOUTUBE_GET_JOB_REPORT"` | Slug da ferramenta do Composio que busca os metadados de um relatório específico gerado por uma tarefa. |
| `SlugGetPlaylistsByID` | `"YOUTUBE_GET_PLAYLISTS_BY_ID"` | Slug da ferramenta do Composio que recupera playlists do YouTube pelos seus identificadores. |
| `SlugGetReportingJob` | `"YOUTUBE_GET_REPORTING_JOB"` | Slug da ferramenta do Composio que consulta uma tarefa de relatório pelo identificador. |
| `SlugGetVideoDetailsBatch` | `"YOUTUBE_GET_VIDEO_DETAILS_BATCH"` | Slug da ferramenta do Composio que busca detalhes de vários vídeos em lote. |
| `SlugGetVideoRating` | `"YOUTUBE_GET_VIDEO_RATING"` | Slug da ferramenta do Composio que verifica a avaliação dada pela conta conectada a um ou mais vídeos. |
| `SlugGetVideoTrainability` | `"YOUTUBE_GET_VIDEO_TRAINABILITY"` | Slug da ferramenta do Composio que consulta a permissão de uso de um vídeo para treinamento. |
| `SlugInsertLiveBroadcastCuepoint` | `"YOUTUBE_INSERT_LIVE_BROADCAST_CUEPOINT"` | Slug da ferramenta do Composio que insere um intervalo comercial em uma transmissão ao vivo. |
| `SlugListAnalyticsGroupItems` | `"YOUTUBE_LIST_ANALYTICS_GROUP_ITEMS"` | Slug da ferramenta do Composio que lista os itens de um grupo do YouTube Analytics. |
| `SlugListAnalyticsGroups` | `"YOUTUBE_LIST_ANALYTICS_GROUPS"` | Slug da ferramenta do Composio que lista os grupos cadastrados no YouTube Analytics. |
| `SlugListCaptionTracks` | `"YOUTUBE_LIST_CAPTION_TRACK"` | Slug da ferramenta do Composio que lista as faixas de legenda de um vídeo. |
| `SlugListChannelMembers` | `"YOUTUBE_LIST_CHANNEL_MEMBERS"` | Slug da ferramenta do Composio que lista os membros ativos do clube de canais. |
| `SlugListChannelSections` | `"YOUTUBE_LIST_CHANNEL_SECTIONS"` | Slug da ferramenta do Composio que lista as seções exibidas na página do canal. |
| `SlugListChannelVideos` | `"YOUTUBE_LIST_CHANNEL_VIDEOS"` | Slug da ferramenta do Composio que lista os vídeos publicados em um canal. |
| `SlugListChannels` | `"YOUTUBE_LIST_CHANNELS"` | Slug da ferramenta do Composio que busca e lista canais do YouTube. |
| `SlugListCommentReplies` | `"YOUTUBE_LIST_COMMENTS"` | Slug da ferramenta do Composio que lista respostas de um comentário específico. |
| `SlugListCommentThreads` | `"YOUTUBE_LIST_COMMENT_THREADS2"` | Slug da ferramenta do Composio que lista tópicos de comentários de vídeos ou canais. |
| `SlugListCommentThreadsLegacy` | `"YOUTUBE_LIST_COMMENT_THREADS"` | Slug da ferramenta legada do Composio para listar tópicos de comentários. |
| `SlugListI18nLanguages` | `"YOUTUBE_LIST_I18N_LANGUAGES"` | Slug da ferramenta do Composio que lista os idiomas suportados pelo YouTube. |
| `SlugListI18nRegions` | `"YOUTUBE_LIST_I18N_REGIONS"` | Slug da ferramenta do Composio que lista as regiões e países suportados pelo YouTube. |
| `SlugListJobReports` | `"YOUTUBE_LIST_JOB_REPORTS"` | Slug da ferramenta do Composio que lista os relatórios produzidos por uma tarefa do YouTube Reporting. |
| `SlugListLiveBroadcasts` | `"YOUTUBE_LIST_LIVE_BROADCASTS"` | Slug da ferramenta do Composio que lista transmissões ao vivo do canal. |
| `SlugListLiveChatMessages` | `"YOUTUBE_LIST_LIVE_CHAT_MESSAGES"` | Slug da ferramenta do Composio que lê mensagens do chat de uma transmissão ao vivo. |
| `SlugListLiveChatModerators` | `"YOUTUBE_LIST_LIVE_CHAT_MODERATORS"` | Slug da ferramenta do Composio que lista os moderadores de um chat ao vivo. |
| `SlugListLiveStreams` | `"YOUTUBE_LIST_LIVE_STREAMS"` | Slug da ferramenta do Composio que lista fluxos de transmissão ao vivo configurados no canal. |
| `SlugListMembershipLevels` | `"YOUTUBE_LIST_MEMBERSHIP_LEVELS"` | Slug da ferramenta do Composio que lista os níveis de assinatura do clube de canais. |
| `SlugListMostPopularVideos` | `"YOUTUBE_LIST_MOST_POPULAR_VIDEOS"` | Slug da ferramenta do Composio que consulta os vídeos mais populares por região e categoria. |
| `SlugListPlaylistImages` | `"YOUTUBE_LIST_PLAYLIST_IMAGES"` | Slug da ferramenta do Composio que lista imagens e miniaturas ligadas a uma playlist. |
| `SlugListPlaylistItems` | `"YOUTUBE_LIST_PLAYLIST_ITEMS"` | Slug da ferramenta do Composio que lista os vídeos pertencentes a uma playlist. |
| `SlugListPosts` | `"YOUTUBE_LIST_POSTS"` | Slug da ferramenta do Composio que lista postagens da aba Comunidade de um canal. |
| `SlugListRatedVideos` | `"YOUTUBE_LIST_RATED_VIDEOS"` | Slug da ferramenta do Composio que lista vídeos marcados com gostei ou não gostei pela conta conectada. |
| `SlugListReportTypes` | `"YOUTUBE_LIST_REPORT_TYPES"` | Slug da ferramenta do Composio que lista os tipos de relatório disponíveis no YouTube Reporting. |
| `SlugListReportingJobs` | `"YOUTUBE_LIST_REPORTING_JOBS"` | Slug da ferramenta do Composio que lista as tarefas de relatório configuradas. |
| `SlugListSuperChatEvents` | `"YOUTUBE_LIST_SUPER_CHAT_EVENTS"` | Slug da ferramenta do Composio que lista os eventos de Super Chat recebidos pelo canal. |
| `SlugListThirdPartyLinks` | `"YOUTUBE_LIST_THIRD_PARTY_LINKS"` | Slug da ferramenta Composio YOUTUBE_LIST_THIRD_PARTY_LINKS para listar vínculos externos do canal. |
| `SlugListUserPlaylists` | `"YOUTUBE_LIST_USER_PLAYLISTS"` | Slug da ferramenta Composio YOUTUBE_LIST_USER_PLAYLISTS para listar as playlists da conta autenticada. |
| `SlugListUserSubscriptions` | `"YOUTUBE_LIST_USER_SUBSCRIPTIONS"` | Slug da ferramenta Composio YOUTUBE_LIST_USER_SUBSCRIPTIONS para listar os canais seguidos pela conta conectada. |
| `SlugListVideoAbuseReportReasons` | `"YOUTUBE_LIST_VIDEO_ABUSE_REPORT_REASONS"` | Slug da ferramenta Composio YOUTUBE_LIST_VIDEO_ABUSE_REPORT_REASONS para listar os motivos de denúncia de vídeo. |
| `SlugListVideoCategories` | `"YOUTUBE_LIST_VIDEO_CATEGORIES"` | Slug da ferramenta Composio YOUTUBE_LIST_VIDEO_CATEGORIES para listar categorias de vídeo por região. |
| `SlugLoadCaptions` | `"YOUTUBE_LOAD_CAPTIONS"` | Slug da ferramenta Composio YOUTUBE_LOAD_CAPTIONS para baixar o conteúdo de uma faixa de legenda. |
| `SlugMarkCommentAsSpam` | `"YOUTUBE_MARK_COMMENT_AS_SPAM"` | Slug da ferramenta Composio YOUTUBE_MARK_COMMENT_AS_SPAM para marcar um comentário como spam. |
| `SlugMultipartUploadVideo` | `"YOUTUBE_MULTIPART_UPLOAD_VIDEO"` | Slug da ferramenta Composio YOUTUBE_MULTIPART_UPLOAD_VIDEO para enviar vídeos em partes. |
| `SlugQueryAnalytics` | `"YOUTUBE_QUERY_ANALYTICS"` | Slug da ferramenta Composio YOUTUBE_QUERY_ANALYTICS para consultar relatórios do YouTube Analytics. |
| `SlugRateVideo` | `"YOUTUBE_RATE_VIDEO"` | Slug da ferramenta Composio YOUTUBE_RATE_VIDEO para avaliar um vídeo ou remover a avaliação. |
| `SlugReportVideoAbuse` | `"YOUTUBE_REPORT_VIDEO_ABUSE"` | Slug da ferramenta Composio YOUTUBE_REPORT_VIDEO_ABUSE para denunciar um vídeo por abuso. |
| `SlugSearch` | `"YOUTUBE_SEARCH_YOU_TUBE"` | Slug da ferramenta Composio YOUTUBE_SEARCH_YOU_TUBE para pesquisar vídeos, canais e playlists no YouTube. |
| `SlugSetChannelWatermark` | `"YOUTUBE_SET_CHANNEL_WATERMARK"` | Slug da ferramenta Composio YOUTUBE_SET_CHANNEL_WATERMARK para definir a marca d'água do canal. |
| `SlugSetCommentModerationStatus` | `"YOUTUBE_SET_COMMENT_MODERATION_STATUS"` | Slug da ferramenta Composio YOUTUBE_SET_COMMENT_MODERATION_STATUS para alterar o estado de moderação de comentários. |
| `SlugStreamLiveChatMessages` | `"YOUTUBE_STREAM_LIVE_CHAT_MESSAGES"` | Slug da ferramenta Composio YOUTUBE_STREAM_LIVE_CHAT_MESSAGES para coletar mensagens do chat ao vivo em fluxo. |
| `SlugSubscribeChannel` | `"YOUTUBE_SUBSCRIBE_CHANNEL"` | Slug da ferramenta Composio YOUTUBE_SUBSCRIBE_CHANNEL para inscrever a conta em um canal. |
| `SlugTransitionLiveBroadcast` | `"YOUTUBE_TRANSITION_LIVE_BROADCAST"` | Slug da ferramenta Composio YOUTUBE_TRANSITION_LIVE_BROADCAST para mudar o estágio de uma transmissão ao vivo. |
| `SlugTransitionLiveChatMessage` | `"YOUTUBE_TRANSITION_LIVE_CHAT_MESSAGE"` | Slug da ferramenta Composio YOUTUBE_TRANSITION_LIVE_CHAT_MESSAGE para encerrar uma enquete no chat ao vivo. |
| `SlugUnsetChannelWatermark` | `"YOUTUBE_UNSET_CHANNEL_WATERMARK"` | Slug da ferramenta Composio YOUTUBE_UNSET_CHANNEL_WATERMARK para remover a marca d'água do canal. |
| `SlugUnsubscribeChannel` | `"YOUTUBE_UNSUBSCRIBE_CHANNEL"` | Slug da ferramenta Composio YOUTUBE_UNSUBSCRIBE_CHANNEL para cancelar a inscrição em um canal. |
| `SlugUpdateAnalyticsGroup` | `"YOUTUBE_UPDATE_ANALYTICS_GROUP"` | Slug da ferramenta Composio YOUTUBE_UPDATE_ANALYTICS_GROUP para atualizar um grupo do YouTube Analytics. |
| `SlugUpdateCaption` | `"YOUTUBE_UPDATE_CAPTION"` | Slug da ferramenta Composio YOUTUBE_UPDATE_CAPTION para atualizar propriedades de uma faixa de legenda. |
| `SlugUpdateChannel` | `"YOUTUBE_UPDATE_CHANNEL"` | Slug da ferramenta Composio YOUTUBE_UPDATE_CHANNEL para atualizar configurações e marca do canal. |
| `SlugUpdateChannelSection` | `"YOUTUBE_UPDATE_CHANNEL_SECTION"` | Slug da ferramenta Composio YOUTUBE_UPDATE_CHANNEL_SECTION para editar uma seção da página do canal. |
| `SlugUpdateComment` | `"YOUTUBE_UPDATE_COMMENT"` | Slug da ferramenta Composio YOUTUBE_UPDATE_COMMENT para editar o texto de um comentário. |
| `SlugUpdateLiveBroadcast` | `"YOUTUBE_UPDATE_LIVE_BROADCAST"` | Slug da ferramenta Composio YOUTUBE_UPDATE_LIVE_BROADCAST para atualizar uma transmissão ao vivo. |
| `SlugUpdateLiveStream` | `"YOUTUBE_UPDATE_LIVE_STREAM"` | Slug da ferramenta Composio YOUTUBE_UPDATE_LIVE_STREAM para atualizar um sinal de transmissão ao vivo. |
| `SlugUpdatePlaylist` | `"YOUTUBE_UPDATE_PLAYLIST"` | Slug da ferramenta Composio YOUTUBE_UPDATE_PLAYLIST para editar metadados e privacidade de uma playlist. |
| `SlugUpdatePlaylistImage` | `"YOUTUBE_UPDATE_PLAYLIST_IMAGE"` | Slug da ferramenta Composio YOUTUBE_UPDATE_PLAYLIST_IMAGE para trocar a imagem de capa de uma playlist. |
| `SlugUpdatePlaylistItem` | `"YOUTUBE_UPDATE_PLAYLIST_ITEM"` | Slug da ferramenta Composio YOUTUBE_UPDATE_PLAYLIST_ITEM para atualizar um item dentro de uma playlist. |
| `SlugUpdatePost` | `"YOUTUBE_UPDATE_POST"` | Slug da ferramenta Composio YOUTUBE_UPDATE_POST para editar o texto de uma publicação do canal. |
| `SlugUpdateThirdPartyLink` | `"YOUTUBE_UPDATE_THIRD_PARTY_LINK"` | Slug da ferramenta Composio YOUTUBE_UPDATE_THIRD_PARTY_LINK para atualizar um vínculo externo do canal. |
| `SlugUpdateThumbnail` | `"YOUTUBE_UPDATE_THUMBNAIL"` | Slug da ferramenta Composio YOUTUBE_UPDATE_THUMBNAIL para atualizar a miniatura de um vídeo. |
| `SlugUpdateVideo` | `"YOUTUBE_UPDATE_VIDEO"` | Slug da ferramenta Composio YOUTUBE_UPDATE_VIDEO para alterar título, descrição, tags e privacidade de um vídeo. |
| `SlugUploadCaptionMedia` | `"YOUTUBE_UPLOAD_CAPTION_MEDIA"` | Slug da ferramenta Composio YOUTUBE_UPLOAD_CAPTION_MEDIA para substituir o arquivo de uma faixa de legenda. |
| `SlugUploadCaptionTrack` | `"YOUTUBE_UPLOAD_CAPTION_TRACK"` | Slug da ferramenta Composio YOUTUBE_UPLOAD_CAPTION_TRACK para enviar uma nova faixa de legenda. |
| `SlugUploadChannelBanner` | `"YOUTUBE_UPLOAD_CHANNEL_BANNER"` | Slug da ferramenta Composio YOUTUBE_UPLOAD_CHANNEL_BANNER para enviar a imagem de banner do canal. |
| `SlugUploadPostImage` | `"YOUTUBE_UPLOAD_POST_IMAGE"` | Slug da ferramenta Composio YOUTUBE_UPLOAD_POST_IMAGE para subir uma imagem de publicação do canal. |
| `SlugUploadVideo` | `"YOUTUBE_UPLOAD_VIDEO"` | Slug da ferramenta Composio YOUTUBE_UPLOAD_VIDEO para enviar um vídeo ao YouTube. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrCaptionTooLarge` | Devolvido por UploadCaption quando o arquivo de legenda ultrapassa o limite de 100 MiB (MaxCaptionBytes). Reduza o tamanho do arquivo ou divida a legenda antes de enviar novamente. |
| `ErrInvalidPrivacyStatus` | Devolvido por UploadVideoStream quando PrivacyStatus não é vazio nem um dos valores aceitos (private, unlisted ou public). Corrija o nível de privacidade e tente novamente. |
| `ErrInvalidThumbnailURL` | Devolvido por SetThumbnail quando a URL da miniatura está vazia, malformada, não usa HTTPS ou contém caracteres de controle. Informe uma URL HTTPS válida para a imagem. |
| `ErrMissingResultField` | Devolvido por atalhos quando a ferramenta responde sucesso sem um identificador essencial (como o ID do vídeo). Confira no YouTube Studio se o recurso já foi criado antes de repetir. |
| `ErrProviderAPI` | Devolvido quando a própria API do YouTube retorna erro durante a execução pelo Composio. Leia Code, Status e Message no ProviderError para ajustar permissões ou cota. |
| `ErrRepeatedPageToken` | Devolvido por ListComments quando o YouTube repete um cursor de paginação já lido na mesma chamada. Aproveite os comentários já retornados e interrompa a paginação. |
| `ErrUnrecognizedResponse` | Devolvido quando a ferramenta retornou sucesso em um formato inesperado para o atalho. Inspecione Raw e LogID no resultado retornado para ler o JSON original. |

