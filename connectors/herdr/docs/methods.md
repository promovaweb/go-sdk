# Referência de métodos do herdr-core SDK para Go

SDK da Promovaweb para você integrar o herdr-core no seu sistema desenvolvido em Go.

## Sumário

- [Client](#client)
  - [`Client.Close`](#clientclose): Encerra a conexão ativa com o herdr-core e libera recursos locais do cliente.
  - [`Client.Connect`](#clientconnect): Abre a conexão de transporte com o herdr-core e executa o handshake hello quando WithAutoHello está ativo.
  - [`Client.Discover`](#clientdiscover): Consulta o documento OpenRPC exposto pelo servidor herdr-core conectado via 'rpc.discover'.
  - [`Client.Hello`](#clienthello): Executa o handshake JSON-RPC 'hello' para negociar versão, geração de protocolo, recursos e modo enquadrado.
- [AttachSession](#attachsession)
  - [`AttachSession.AutomaticInput`](#attachsessionautomaticinput): Informa se o herdr-core confirmou suporte a quadros separados de resposta automática do terminal (tipo 6).
  - [`AttachSession.Channel`](#attachsessionchannel): Devolve o identificador numérico do canal binário atribuído pelo herdr-core a esta sessão.
  - [`AttachSession.Close`](#attachsessionclose): Desconecta a sessão de forma limpa dentro do tempo limite configurado sem encerrar o processo que roda no terminal.
  - [`AttachSession.CloseReason`](#attachsessionclosereason): Retorna o motivo estruturado enviado pelo herdr-core ao fechar o canal (código de saída, sinal ou perda de controle).
  - [`AttachSession.Detach`](#attachsessiondetach): Envia quadro CLOSE vazio para desacoplar o visualizador sem matar o programa do terminal, aguardando confirmação limitada por ctx.
  - [`AttachSession.Done`](#attachsessiondone): Retorna um canal somente leitura fechado assim que a sessão termina por fim do processo, desconexão ou queda de transporte.
  - [`AttachSession.Focus`](#attachsessionfocus): Notifica a janela acoplada se o visualizador ganhou ou perdeu o foco visual.
  - [`AttachSession.Frames`](#attachsessionframes): Retorna um iterador de uso único que entrega cada quadro ordenado da sessão até CLOSE, cancelamento ou erro.
  - [`AttachSession.Read`](#attachsessionread): Lê bytes brutos da saída do terminal (quadros DATA) para o slice p, repondo crédito de fluxo automaticamente quando habilitado.
  - [`AttachSession.ReadFrame`](#attachsessionreadframe): Lê o próximo quadro ordenado (DATA, RESIZE, SIZE_CONTROL ou CLOSE) respeitando o cancelamento de ctx.
  - [`AttachSession.Resize`](#attachsessionresize): Envia quadro de redimensionamento (tipo 3) atualizando largura e altura da grade do terminal em colunas e linhas.
  - [`AttachSession.ResizeNotifications`](#attachsessionresizenotifications): Indica se todo o caminho da sessão confirmou o envio de avisos de mudança de grade para observadores antes de redesenhos.
  - [`AttachSession.SendCredit`](#attachsessionsendcredit): Envia confirmação de fluxo (tipo 1) avisando o núcleo que n bytes de saída já foram consumidos pelo leitor.
  - [`AttachSession.SendFacts`](#attachsessionsendfacts): Envia metadados visuais (tipo 5) com cores, dimensões de célula e grade preferida do visualizador sem assumir controle de tamanho.
  - [`AttachSession.SizeControl`](#attachsessionsizecontrol): Informa se o herdr-core confirmou suporte a quadros ordenados de liderança de tamanho (tipo 7).
  - [`AttachSession.Terminal`](#attachsessionterminal): Retorna a fotografia inicial da sessão devolvida pelo herdr-core no momento em que o acoplamento foi aceito.
  - [`AttachSession.Write`](#attachsessionwrite): Envia bytes de digitação humana ao terminal divididos automaticamente em quadros DATA sem registrar o conteúdo em logs.
  - [`AttachSession.WriteAutomaticInput`](#attachsessionwriteautomaticinput): Envia respostas geradas automaticamente pelo emulador (como respostas de consulta de cores ou modo 2048) usando quadro tipo 6 quando negociado ou DATA caso contrário.
- [Documents](#documents)
  - [`Documents.Get`](#documentsget): Lê um documento JSON versionado armazenado no herdr-core pelo nome.
  - [`Documents.Set`](#documentsset): Grava um documento JSON versionado no herdr-core usando controle otimista de versão. Não repete automaticamente em caso de falha.
- [Events](#events)
  - [`Events.Subscribe`](#eventssubscribe): Abre uma assinatura contínua de eventos em tempo real do herdr-core com filtros por terminal, filhos, documentos ou etiquetas.
- [Files](#files)
  - [`Files.Edit`](#filesedit): Aplica substituições exatas de texto (old por new) em um arquivo no host alvo. Atenção: modifica o arquivo no disco e não repete automaticamente.
  - [`Files.Read`](#filesread): Lê linhas de um arquivo de texto na máquina local ou remota através do herdr-core.
  - [`Files.Write`](#fileswrite): Grava ou sobrescreve um arquivo na máquina alvo via herdr-core. Atenção: altera arquivos reais no disco alvo e não repete automaticamente em falha.
- [Machines](#machines)
  - [`Machines.Add`](#machinesadd): Cadastra uma nova máquina remota no herdr-core. Não repete automaticamente em falha.
  - [`Machines.Connect`](#machinesconnect): Inicia ou força a conexão do herdr-core com uma máquina remota cadastrada. Não repete automaticamente.
  - [`Machines.Exec`](#machinesexec): Executa um comando diretamente na máquina local ou remota sem abrir um terminal interativo. Atenção: roda processos reais no host alvo e nunca repete automaticamente.
  - [`Machines.List`](#machineslist): Lista todas as máquinas remotas cadastradas no herdr-core e seu estado atual de conexão.
  - [`Machines.Remove`](#machinesremove): Remove o cadastro de uma máquina remota do herdr-core. Atenção: ação irreversível que desvincula a máquina do core. Nunca repete automaticamente.
  - [`Machines.Rename`](#machinesrename): Renomeia uma máquina remota já cadastrada no herdr-core. Não repete automaticamente.
- [Server](#server)
  - [`Server.Restart`](#serverrestart): Solicita o reinício do daemon herdr-core. Atenção: interrompe e reinicia o servidor em execução (afetando sessões ativas) e nunca repete automaticamente.
  - [`Server.Status`](#serverstatus): Consulta o estado operacional do daemon herdr-core, incluindo PID, tempo de atividade, versão e contagem de terminais.
  - [`Server.Stop`](#serverstop): Solicita o encerramento completo do daemon herdr-core. Atenção: encerra o servidor e todos os terminais gerenciados por ele; nunca repete automaticamente.
- [Templates](#templates)
  - [`Templates.List`](#templateslist): Lista os templates de terminal configurados no herdr-core, com nome, comando e descrição.
- [Terminals](#terminals)
  - [`Terminals.Attach`](#terminalsattach): Abre uma sessão interativa binária (attach) conectada à tela ao vivo de um terminal, com controle de fluxo e redimensionamento.
  - [`Terminals.Get`](#terminalsget): Consulta os detalhes completos de um terminal específico pelo endereço ou nome.
  - [`Terminals.Interrupt`](#terminalsinterrupt): Tenta interromper o trabalho em andamento em um terminal (enviando sinal/tecla de interrupção) e aguarda o desfecho. Não repete automaticamente.
  - [`Terminals.Keep`](#terminalskeep): Marca ou desmarca um terminal para ser mantido após encerrar, evitando remoção automática. Não repete automaticamente.
  - [`Terminals.Keys`](#terminalskeys): Envia uma sequência de teclas especiais ou atalhos (como Enter, Escape ou Ctrl+C) para um terminal. Não repete automaticamente.
  - [`Terminals.Kill`](#terminalskill): Encerra forçadamente o processo em execução em um terminal. Atenção: interrompe imediatamente o processo em andamento e nunca repete automaticamente.
  - [`Terminals.Label`](#terminalslabel): Define ou atualiza etiquetas chave-valor em um terminal para organização e filtros. Não repete automaticamente.
  - [`Terminals.List`](#terminalslist): Lista os terminais gerenciados pelo herdr-core, podendo incluir terminais finalizados e filtrar por etiquetas.
  - [`Terminals.OpenUpload`](#terminalsopenupload): Inicia uma transferência em partes para um terminal, devolvendo um *Upload para enviar blocos e finalizar ou abortar. Não repete automaticamente.
  - [`Terminals.Put`](#terminalsput): Envia um arquivo pequeno em memória diretamente para a pasta de arquivos recebidos de um terminal (até MaxPutBytes). Não repete automaticamente.
  - [`Terminals.PutReader`](#terminalsputreader): Lê um io.Reader em blocos e envia o arquivo completo para um terminal usando o protocolo fragmentado. Não repete automaticamente.
  - [`Terminals.Read`](#terminalsread): Lê o conteúdo atual da tela ou o histórico recente de linhas de um terminal.
  - [`Terminals.Remove`](#terminalsremove): Remove definitivamente um terminal finalizado do registro do herdr-core. Atenção: apaga o registro e histórico do terminal sem desfazer. Nunca repete automaticamente.
  - [`Terminals.Run`](#terminalsrun): Cria e inicia um novo terminal no herdr-core executando o comando ou linha informada. Atenção: inicia um processo real na máquina alvo e nunca repete automaticamente.
  - [`Terminals.Send`](#terminalssend): Envia texto para um terminal ativo, podendo condicionar o envio ao status atual ou aguardar resposta. Atenção: digita diretamente no processo em execução e nunca repete automaticamente.
  - [`Terminals.Wait`](#terminalswait): Aguarda até que um terminal (ou seus filhos) mude de estado, produza saída, encerre ou atinja o tempo limite.
- [Upload](#upload)
  - [`Upload.Abort`](#uploadabort): Cancela a transferência em andamento no herdr-core (terminal.put_abort) e fecha a conexão dedicada descartando os blocos enviados.
  - [`Upload.Close`](#uploadclose): Encerra a conexão dedicada da transferência imediatamente, fazendo o herdr-core descartar qualquer envio inacabado.
  - [`Upload.Finish`](#uploadfinish): Conclui a transferência (terminal.put_finish) gravando o arquivo atomicamente ao lado do terminal e fechando a conexão dedicada. Não repete sozinha.
  - [`Upload.Offset`](#uploadoffset): Retorna o total acumulado de bytes brutos já confirmados pelo herdr-core nesta transferência.
  - [`Upload.TransferID`](#uploadtransferid): Devolve o identificador hexadecimal da transferência aceito pelo herdr-core.
  - [`Upload.WriteChunk`](#uploadwritechunk): Envia o próximo bloco de bytes do arquivo no deslocamento atual (terminal.put_chunk) sem expor os dados em logs e sem retry automático.
- [Opções de configuração](#opções-de-configuração)
  - [`WithAutoHello`](#withautohello): Define se o cliente executa automaticamente o handshake hello ao conectar pela primeira vez.
  - [`WithAutoStart`](#withautostart): Autoriza ou bloqueia iniciar automaticamente o daemon herdr-core se nenhum processo estiver escutando no socket.
  - [`WithCommand`](#withcommand): Configura um processo filho personalizado cujo stdin e stdout servem de transporte JSON-RPC para o cliente.
  - [`WithDialFunc`](#withdialfunc): Fornece uma função customizada que abre a conexão de transporte (net.Conn) do cliente.
  - [`WithEnv`](#withenv): Define o conjunto de variáveis de ambiente usado ao iniciar processos auxiliares de transporte.
  - [`WithHCConnect`](#withhcconnect): Configura o cliente para falar com o herdr-core usando o subcomando 'hc connect' pelo binário informado.
  - [`WithLogger`](#withlogger): Configura um *slog.Logger para registrar eventos de depuração de transporte e chamadas JSON-RPC sem vazar segredos.
  - [`WithMaxMessageBytes`](#withmaxmessagebytes): Define o limite máximo de bytes por mensagem JSON-RPC aceita ou enviada pelo cliente.
  - [`WithSSH`](#withssh): Configura o cliente para conectar a um herdr-core remoto através de SSH seguro.
  - [`WithSession`](#withsession): Define o nome da sessão local do herdr-core usada para resolver o caminho do socket Unix.
  - [`WithSocketPath`](#withsocketpath): Define explicitamente o caminho do socket Unix local ao qual o cliente se conectará.
  - [`WithTimeout`](#withtimeout): Define o tempo limite padrão para chamadas JSON-RPC feitas pelo cliente.
  - [`WithVerifySocketOwner`](#withverifysocketowner): Habilita ou desabilita a verificação de que o socket Unix pertence ao mesmo usuário do processo atual.
- [Funções auxiliares](#funções-auxiliares)
  - [`NewClient`](#newclient): Cria um cliente do herdr-core configurado com as opções informadas, sem abrir conexão imediata.
  - [`NewClientFromEnv`](#newclientfromenv): Cria um cliente do herdr-core lendo variáveis de ambiente (como sessão e socket) combinadas com opções explícitas.
  - [`NewSecret`](#newsecret): Encapsula um texto sensível em Secret para mascará-lo automaticamente em logs, fmt e JSON.
  - [`ResolveSocketPath`](#resolvesocketpath): Calcula o caminho do socket Unix do herdr-core para uma sessão sem tentar conectar a ele.
  - [`WithAttachAutoCredit`](#withattachautocredit): Controla se a sessão de attach devolve créditos de fluxo automaticamente ao servidor conforme o consumidor lê frames.
  - [`WithAttachCreditThreshold`](#withattachcreditthreshold): Define quantos bytes precisam ser lidos no attach antes de emitir um novo frame de crédito.
  - [`WithAttachDetachTimeout`](#withattachdetachtimeout): Define quanto tempo o encerramento da sessão de attach aguarda confirmação limpa antes de fechar a conexão.
  - [`WithAttachFrameBuffer`](#withattachframebuffer): Define a capacidade do canal em memória que armazena frames recebidos na sessão de attach.
  - [`WithAttachMaxFrameBytes`](#withattachmaxframebytes): Limita o tamanho máximo em bytes aceito por frame binário durante o attach.
  - [`WithEventBuffer`](#witheventbuffer): Define a capacidade do buffer de eventos em memória para Events.Subscribe.
  - [`WithEventIdleTimeout`](#witheventidletimeout): Define quanto tempo Events.Subscribe aguarda sem receber nenhum evento antes de encerrar ou reconectar.
  - [`WithOnEventDropped`](#withoneventdropped): Registra um callback chamado sempre que um evento é descartado pela política de consumidor lento.
  - [`WithReconnect`](#withreconnect): Habilita ou desabilita reconexão automática em Events.Subscribe quando a conexão cai.
  - [`WithReconnectBackoff`](#withreconnectbackoff): Ajusta os intervalos inicial e máximo de espera entre tentativas de reconexão em Events.Subscribe.
  - [`WithSSHBinary`](#withsshbinary): Substitui o caminho do executável ssh usado pelo transporte WithSSH.
  - [`WithSSHConnectTimeout`](#withsshconnecttimeout): Define o tempo limite para estabelecer a conexão SSH inicial.
  - [`WithSSHIdentityFile`](#withsshidentityfile): Especifica o caminho do arquivo de chave privada SSH usado na autenticação.
  - [`WithSSHKnownHostsFile`](#withsshknownhostsfile): Especifica o arquivo known_hosts usado para verificar a identidade do servidor SSH.
  - [`WithSSHPort`](#withsshport): Define a porta TCP usada na conexão SSH remota.
  - [`WithSSHRemoteHC`](#withsshremotehc): Define o nome ou caminho do binário hc executado na máquina remota via SSH.
  - [`WithSSHSession`](#withsshsession): Escolhe o nome da sessão do herdr-core na máquina remota conectada por SSH.
  - [`WithSlowConsumerPolicy`](#withslowconsumerpolicy): Escolhe como Events.Subscribe reage quando o buffer de eventos enche (bloquear, descartar mais novo ou descartar mais antigo).
- [Constantes e enums](#constantes-e-enums)
- [Erros exportados](#erros-exportados)

## Client

Conexão principal com o herdr-core: abertura de transporte, handshake hello, descoberta OpenRPC e encerramento.

### Client.Close

Encerra a conexão ativa com o herdr-core e libera recursos locais do cliente.

**Quando usar:** Use com defer logo após criar e conectar o cliente para evitar vazamento de descritores.

**Rota da API:** Operação local de fechamento do transporte do cliente sem chamada remota.

```go
func (c *Client) Close() error
```

**Retorno:** `error`. Nil ou erro encontrado ao fechar o transporte subjacente.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
if err := client.Close(); err != nil {
	return err
}
```

### Client.Connect

Abre a conexão de transporte com o herdr-core e executa o handshake hello quando WithAutoHello está ativo.

**Quando usar:** Use para estabelecer a conexão antecipadamente e validar compatibilidade de protocolo antes de chamar serviços.

**Rota da API:** Abre o transporte JSON-RPC 2.0 (socket Unix, SSH ou hc connect) sem rota HTTP REST.

```go
func (c *Client) Connect(ctx context.Context) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |

**Retorno:** `error`. Nil se conectado e validado, ou erro de transporte ou geração incompatível.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
if err := client.Connect(ctx); err != nil {
	return err
}
```

### Client.Discover

Consulta o documento OpenRPC exposto pelo servidor herdr-core conectado via 'rpc.discover'.

**Quando usar:** Use para inspecionar dinamicamente os métodos e schemas suportados pela instância conectada.

**Rota da API:** Chamada JSON-RPC 2.0 'rpc.discover' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (c *Client) Discover(ctx context.Context) (json.RawMessage, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |

**Retorno:** `(json.RawMessage, error)`. JSON bruto (json.RawMessage) com a especificação OpenRPC do servidor.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
spec, err := client.Discover(ctx)
if err != nil {
	return err
}
fmt.Println(len(spec))
```

### Client.Hello

Executa o handshake JSON-RPC 'hello' para negociar versão, geração de protocolo, recursos e modo enquadrado.

**Quando usar:** Use quando desabilitou WithAutoHello ou quer consultar explicitamente os recursos suportados pelo core.

**Rota da API:** Chamada JSON-RPC 2.0 'hello' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (c *Client) Hello(ctx context.Context, opts *HelloOptions) (HelloResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `opts.Generation` | `*uint32` | Não | Geração do protocolo solicitada pelo cliente. |
| `opts.Framed` | `*bool` | Não | Solicita enquadramento binário na conexão. |
| `opts.Core.ID` | `string` | Sim | Identificador único da instância do core. |
| `opts.Core.Name` | `string` | Sim | Nome da sessão ou instância do core. |
| `opts.CallsYou` | `*string` | Não | Identificação amigável do cliente informada ao servidor. |
| `opts.Features` | `[]string` | Não | Lista de recursos opcionais desejados pelo cliente. |

**Retorno:** `(HelloResult, error)`. Resultado do handshake (HelloResult) com versão, geração, métodos e recursos disponíveis.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Generation` | `uint32` | Geração do protocolo ativa na conexão. |
| `Version` | `string` | Versão do daemon herdr-core conectado. |
| `Core` | `CoreInfo` | Identificação da instância do core. |
| `Framed` | `bool` | Indica se o enquadramento binário foi negociado. |
| `Methods` | `[]string` | Lista de métodos JSON-RPC suportados por esta instância do core. |
| `Features` | `[]string` | Lista de recursos opcionais habilitados pelo servidor. |
| `KeepsRunningAfterLogout` | `*bool` | Indica se o daemon permanece ativo após logout do usuário. |
| `LogoutLingerUser` | `*string` | Usuário configurado com linger para manter o daemon após logout. |
| `LoginSession` | `*LoginSession` | Informações da sessão gráfica ou de login do sistema. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
framed := true
res, err := client.Hello(ctx, &herdrcore.HelloOptions{Framed: &framed})
if err != nil {
	return err
}
fmt.Println(res.Version, res.Generation)
```

## AttachSession

Sessão interativa binária conectada a um terminal vivo para ler saída, enviar entrada, controlar tamanho da grade e desconectar sem encerrar o processo.

### AttachSession.AutomaticInput

Informa se o herdr-core confirmou suporte a quadros separados de resposta automática do terminal (tipo 6).

**Quando usar:** Verifique se respostas geradas pelo emulador sairão em quadro dedicado ou recairão no quadro DATA comum.

**Rota da API:** Leitura local da capacidade negociada na abertura da sessão, sem chamada de rede.

```go
func (s *AttachSession) AutomaticInput() bool
```

**Retorno:** `bool`. Booleano true quando o recurso foi confirmado na negociação.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
fmt.Println(sess.AutomaticInput())
```

### AttachSession.Channel

Devolve o identificador numérico do canal binário atribuído pelo herdr-core a esta sessão.

**Quando usar:** Correlacione logs locais com o número do canal reportado pelo servidor.

**Rota da API:** Leitura local do estado da sessão sem chamada de rede.

```go
func (s *AttachSession) Channel() uint32
```

**Retorno:** `uint32`. Inteiro uint32 com o identificador do canal.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
fmt.Println(sess.Channel())
```

### AttachSession.Close

Desconecta a sessão de forma limpa dentro do tempo limite configurado sem encerrar o processo que roda no terminal.

**Quando usar:** Chame em defer logo após abrir a sessão para liberar goroutines e a conexão dedicada.

**Rota da API:** Envia quadro binário CLOSE (tipo 2) e fecha o socket local; não usa HTTP REST.

```go
func (s *AttachSession) Close() error
```

**Retorno:** `error`. Erro eventual ao fechar a conexão subjacente.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
if err := sess.Close(); err != nil {
	return err
}
```

### AttachSession.CloseReason

Retorna o motivo estruturado enviado pelo herdr-core ao fechar o canal (código de saída, sinal ou perda de controle).

**Quando usar:** Consulte depois que Read retornar io.EOF ou Done fechar para saber por que a sessão terminou.

**Rota da API:** Leitura local do motivo recebido no quadro CLOSE, sem chamada de rede.

```go
func (s *AttachSession) CloseReason() (AttachCloseReason, bool)
```

**Retorno:** `(AttachCloseReason, bool)`. Par (AttachCloseReason, bool) indicando se o núcleo enviou um motivo explícito.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Reason` | `TerminalReason` | Causa do encerramento ou perda do canal (como "exited", "killed", "server_stop", "signaled" ou "size_control_lost"). |
| `ExitCode` | `*int32` | Código de saída do processo quando terminou normalmente. |
| `Signal` | `*int32` | Número do sinal que encerrou o processo, quando aplicável. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
reason, ok := sess.CloseReason()
fmt.Println(ok, reason.Reason)
```

### AttachSession.Detach

Envia quadro CLOSE vazio para desacoplar o visualizador sem matar o programa do terminal, aguardando confirmação limitada por ctx.

**Quando usar:** Prefira quando quiser controlar explicitamente o prazo de desconexão via context.Context.

**Rota da API:** Envia quadro binário CLOSE (tipo 2) sobre o canal dedicado do herdr-core, sem rota HTTP REST.

```go
func (s *AttachSession) Detach(ctx context.Context) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |

**Retorno:** `error`. Erro de transporte ou de cancelamento de contexto, se ocorrer.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
if err := sess.Detach(ctx); err != nil {
	return err
}
```

### AttachSession.Done

Retorna um canal somente leitura fechado assim que a sessão termina por fim do processo, desconexão ou queda de transporte.

**Quando usar:** Use em blocos select para encerrar goroutines paralelas quando a sessão acabar.

**Rota da API:** Sinalização interna em memória da sessão, sem chamada de rede.

```go
func (s *AttachSession) Done() <-chan struct{}
```

**Retorno:** `<-chan struct{}`. Canal <-chan struct{} fechado ao término da sessão.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
select {
case <-sess.Done():
case <-ctx.Done():
}
```

### AttachSession.Focus

Notifica a janela acoplada se o visualizador ganhou ou perdeu o foco visual.

**Quando usar:** Repasse eventos de foco da interface gráfica para aplicativos que ajustam cursor ou tema conforme o foco.

**Rota da API:** Envia quadro binário FOCUS (tipo 4) no canal da sessão, sem rota HTTP REST.

```go
func (s *AttachSession) Focus(ctx context.Context, focused bool) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `focused` | `bool` | Sim | Verdadeiro quando o visualizador ganhou foco; falso quando perdeu. |

**Retorno:** `error`. Erro se o contexto expirar ou a sessão estiver encerrada.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
if err := sess.Focus(ctx, true); err != nil {
	return err
}
```

### AttachSession.Frames

Retorna um iterador de uso único que entrega cada quadro ordenado da sessão até CLOSE, cancelamento ou erro.

**Quando usar:** Percorra com for range saída de dados e eventos de redimensionamento ou controle de tamanho na ordem exata.

**Rota da API:** Iterador Go que lê quadros binários do canal da sessão, sem rota HTTP REST.

```go
func (s *AttachSession) Frames(ctx context.Context) iter.Seq2[AttachFrame, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |

**Retorno:** `iter.Seq2[AttachFrame, error]`. iter.Seq2[AttachFrame, error] emitindo cada quadro recebido.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
for frame, err := range sess.Frames(ctx) {
	if err != nil {
		return err
	}
	fmt.Println(frame.Kind)
	break
}
```

### AttachSession.Read

Lê bytes brutos da saída do terminal (quadros DATA) para o slice p, repondo crédito de fluxo automaticamente quando habilitado.

**Quando usar:** Integre a sessão diretamente com io.Reader ou io.Copy ignorando quadros de controle.

**Rota da API:** Consome quadros binários DATA (tipo 0) do canal da sessão, sem rota HTTP REST.

```go
func (s *AttachSession) Read(p []byte) (int, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `p` | `[]byte` | Sim | Buffer de destino onde os bytes da saída do terminal serão copiados. |

**Retorno:** `(int, error)`. Quantidade de bytes copiados e erro (io.EOF quando a sessão encerra).

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
buf := make([]byte, 1024)
n, err := sess.Read(buf)
if err != nil {
	return err
}
fmt.Println(n)
```

### AttachSession.ReadFrame

Lê o próximo quadro ordenado (DATA, RESIZE, SIZE_CONTROL ou CLOSE) respeitando o cancelamento de ctx.

**Quando usar:** Use em loops customizados que precisam reagir tanto à saída de bytes quanto a eventos de controle.

**Rota da API:** Lê um quadro binário do canal da sessão no transporte do herdr-core, sem rota HTTP REST.

```go
func (s *AttachSession) ReadFrame(ctx context.Context) (AttachFrame, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |

**Retorno:** `(AttachFrame, error)`. Próximo AttachFrame recebido ou erro de contexto/transporte.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Kind` | `FrameKind` | Tipo do quadro recebido (FrameData, FrameResize, FrameSizeControl, FrameClose ou tipo futuro). |
| `Data` | `[]byte` | Bytes brutos da saída do terminal em FrameData (ou carga bruta em tipos desconhecidos). |
| `Cols` | `uint16` | Largura da grade em colunas para quadros FrameResize e FrameSizeControl. |
| `Rows` | `uint16` | Altura da grade em linhas para quadros FrameResize e FrameSizeControl. |
| `Leads` | `bool` | Indica se este visualizador lidera atualmente o controle de tamanho da grade. |
| `CloseReason` | `*AttachCloseReason` | Motivo decodificado do encerramento quando Kind é FrameClose. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
frame, err := sess.ReadFrame(ctx)
if err != nil {
	return err
}
fmt.Println(frame.Kind, len(frame.Data))
```

### AttachSession.Resize

Envia quadro de redimensionamento (tipo 3) atualizando largura e altura da grade do terminal em colunas e linhas.

**Quando usar:** Chame sempre que a janela do visualizador mudar de tamanho (rejeitado em sessões somente observação).

**Rota da API:** Envia quadro binário RESIZE (tipo 3) sobre o canal dedicado, sem rota HTTP REST.

```go
func (s *AttachSession) Resize(ctx context.Context, cols, rows uint16) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `cols` | `uint16` | Sim | Nova largura do terminal em colunas (mínimo 1). |
| `rows` | `uint16` | Sim | Nova altura do terminal em linhas (mínimo 1). |

**Retorno:** `error`. Erro se os parâmetros forem inválidos, a sessão for observe-only ou o envio falhar.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
if err := sess.Resize(ctx, 140, 45); err != nil {
	return err
}
```

### AttachSession.ResizeNotifications

Indica se todo o caminho da sessão confirmou o envio de avisos de mudança de grade para observadores antes de redesenhos.

**Quando usar:** Consulte em clientes observadores para saber se podem confiar em quadros RESIZE ordenados.

**Rota da API:** Leitura local da capacidade negociada na abertura da sessão, sem chamada de rede.

```go
func (s *AttachSession) ResizeNotifications() bool
```

**Retorno:** `bool`. Booleano true quando avisos de redimensionamento estão ativos.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
fmt.Println(sess.ResizeNotifications())
```

### AttachSession.SendCredit

Envia confirmação de fluxo (tipo 1) avisando o núcleo que n bytes de saída já foram consumidos pelo leitor.

**Quando usar:** Use somente quando desativar o crédito automático e quiser controlar a contrapressão manualmente.

**Rota da API:** Envia quadro binário CREDIT (tipo 1) no canal da sessão, sem rota HTTP REST.

```go
func (s *AttachSession) SendCredit(ctx context.Context, n uint32) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `n` | `uint32` | Sim | Quantidade de bytes consumidos a devolver à janela de fluxo. |

**Retorno:** `error`. Erro se o contexto expirar ou o envio falhar.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
if err := sess.SendCredit(ctx, 4096); err != nil {
	return err
}
```

### AttachSession.SendFacts

Envia metadados visuais (tipo 5) com cores, dimensões de célula e grade preferida do visualizador sem assumir controle de tamanho.

**Quando usar:** Informe características da tela do emulador ao acoplar ou ao trocar tema de cores.

**Rota da API:** Envia quadro binário FACTS (tipo 5) no canal da sessão, sem rota HTTP REST.

```go
func (s *AttachSession) SendFacts(ctx context.Context, facts AttachDisplayFacts) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `facts.BG` | `*string` | Não | Cor padrão de fundo no formato hexadecimal "#rrggbb". |
| `facts.Cell` | `*[2]uint32` | Não | Dimensões da célula de fonte em pixels como [largura, altura]. |
| `facts.Cursor` | `*string` | Não | Cor do cursor no formato hexadecimal "#rrggbb". |
| `facts.FG` | `*string` | Não | Cor padrão de primeiro plano no formato hexadecimal "#rrggbb". |
| `facts.Size.Cols` | `uint16` | Sim | Número inicial de colunas. |
| `facts.Size.Rows` | `uint16` | Sim | Número inicial de linhas. |

**Retorno:** `error`. Erro se o payload exceder o limite do quadro ou a escrita falhar.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
fg := "#e2e8f0"
bg := "#0f172a"
if err := sess.SendFacts(ctx, herdrcore.AttachDisplayFacts{FG: &fg, BG: &bg}); err != nil {
	return err
}
```

### AttachSession.SizeControl

Informa se o herdr-core confirmou suporte a quadros ordenados de liderança de tamanho (tipo 7).

**Quando usar:** Verifique antes de depender do campo Leads nos quadros recebidos para coordenar múltiplos visualizadores.

**Rota da API:** Leitura local da capacidade negociada na abertura da sessão, sem chamada de rede.

```go
func (s *AttachSession) SizeControl() bool
```

**Retorno:** `bool`. Booleano true quando o controle ordenado de tamanho foi negociado.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
fmt.Println(sess.SizeControl())
```

### AttachSession.Terminal

Retorna a fotografia inicial da sessão devolvida pelo herdr-core no momento em que o acoplamento foi aceito.

**Quando usar:** Leia endereço, nome, pasta ou programa do terminal sem fazer uma nova consulta RPC.

**Rota da API:** Leitura local do snapshot armazenado na sessão, sem chamada de rede.

```go
func (s *AttachSession) Terminal() Terminal
```

**Retorno:** `Terminal`. Estrutura Terminal capturada na abertura da sessão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Address` | `string` | Endereço curto único do terminal (por exemplo, t1). |
| `Name` | `*string` | Nome amigável atribuído ao terminal. |
| `Labels` | `map[string]string` | Etiquetas chave-valor associadas ao terminal. |
| `Argv` | `[]string` | Argumentos usados para iniciar o terminal. |
| `Cwd` | `string` | Diretório de trabalho do terminal. |
| `State` | `TerminalState` | Indica se o terminal está ativo (live) ou encerrado (finished). |
| `CreatedMS` | `uint64` | Instante de criação do terminal em milissegundos. |
| `FinishedMS` | `*uint64` | Instante de encerramento em milissegundos, quando finalizado. |
| `ExitCode` | `*int32` | Código numérico de saída do processo, quando encerrado. |
| `Signal` | `*int32` | Sinal que encerrou o processo, quando finalizado por sinal. |
| `Reason` | `*TerminalReason` | Motivo do encerramento quando o terminal já terminou. |
| `PID` | `*uint32` | PID do processo principal do terminal. |
| `Parent` | `*string` | Endereço do terminal pai, quando existe. |
| `Notify` | `bool` | Configuração de notificações do terminal. |
| `DieWithParent` | `bool` | Indica se o terminal encerra junto com o pai. |
| `Keep` | `bool` | Indica se o terminal é preservado após terminar. |
| `RemoveOnExit` | `bool` | Indica se o terminal é removido automaticamente ao sair. |
| `Screen` | `ScreenQuality` | Qualidade da captura de tela disponível para este terminal. |
| `Cols` | `uint16` | Largura atual do terminal em colunas. |
| `Rows` | `uint16` | Altura atual do terminal em linhas. |
| `Title` | `string` | Título atual da janela ou aba reportado pelo processo. |
| `Identity` | `string` | Identificação do aplicativo ou agente reconhecido no terminal. |
| `Template` | `*string` | Nome do template usado para criar o terminal, se houver. |
| `Foreground` | `*Foreground` | Dados do processo atualmente em primeiro plano. |
| `Status` | `*Status` | Estado estruturado reportado pelo agente ou aplicativo. |
| `StatusMS` | `*uint64` | Instante da última atualização de status em milissegundos. |
| `Records` | `map[string]Status` | Indica se o terminal grava histórico estruturado de eventos. |
| `Reported` | `bool` | Metadados adicionais reportados pelo processo. |
| `Turn` | `uint64` | Contador de turnos de interação no terminal. |
| `FirstMessage` | `*FirstMessage` | Estado da entrega da primeira mensagem enviada ao terminal. |
| `Submit` | `*string` | Sequência configurada para submeter texto enviado ao terminal. |
| `Stop` | `*string` | Sequência ou estratégia configurada para interromper o processo. |
| `PasteGapMS` | `*uint64` | Intervalo em milissegundos usado ao colar texto no terminal. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
t := sess.Terminal()
fmt.Println(t.Address, t.Name)
```

### AttachSession.Write

Envia bytes de digitação humana ao terminal divididos automaticamente em quadros DATA sem registrar o conteúdo em logs.

**Quando usar:** Envie comandos ou teclas digitadas pelo usuário (rejeitado em sessões somente observação).

**Rota da API:** Envia quadros binários DATA (tipo 0) no canal da sessão, sem rota HTTP REST.

```go
func (s *AttachSession) Write(p []byte) (int, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `p` | `[]byte` | Sim | Bytes de entrada humana a transmitir ao terminal. |

**Retorno:** `(int, error)`. Quantidade de bytes enviados e eventual erro.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
n, err := sess.Write([]byte("ls\n"))
if err != nil {
	return err
}
fmt.Println(n)
```

### AttachSession.WriteAutomaticInput

Envia respostas geradas automaticamente pelo emulador (como respostas de consulta de cores ou modo 2048) usando quadro tipo 6 quando negociado ou DATA caso contrário.

**Quando usar:** Diferencie respostas automáticas do terminal de teclas digitadas pela pessoa.

**Rota da API:** Envia quadro binário AUTOMATIC_INPUT (tipo 6) ou DATA (tipo 0) no canal da sessão, sem rota HTTP REST.

```go
func (s *AttachSession) WriteAutomaticInput(ctx context.Context, data []byte) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `data` | `[]byte` | Sim | Bytes de resposta gerados pelo emulador de terminal. |

**Retorno:** `error`. Erro se a sessão for observe-only, encerrada ou o contexto expirar.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
defer sess.Close()
if err := sess.WriteAutomaticInput(ctx, []byte("\x1b[?2048;1$y")); err != nil {
	return err
}
```

## Documents

Leitura e gravação de documentos JSON versionados no herdr-core com controle otimista de concorrência.

### Documents.Get

Lê um documento JSON versionado armazenado no herdr-core pelo nome.

**Quando usar:** Use para recuperar estado compartilhado e obter a versão atual antes de gravar com Documents.Set.

**Rota da API:** Chamada JSON-RPC 2.0 'doc.get' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *DocumentsService) Get(ctx context.Context, name string, opts *DocGetOptions) (DocGetResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `name` | `string` | Sim | Nome identificador do documento no core. |
| `opts.On` | `*string` | Não | Nome da máquina remota onde buscar o documento; vazio consulta o core local. |

**Retorno:** `(DocGetResult, error)`. Valor bruto e número de versão atual do documento (DocGetResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Value` | `json.RawMessage` | Conteúdo JSON bruto armazenado no documento. |
| `Version` | `uint64` | Número de versão atual usado para controle otimista em Documents.Set. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
doc, err := client.Documents.Get(ctx, "config-workspace", nil)
if err != nil {
	return err
}
fmt.Println(doc.Version, len(doc.Value))
```

### Documents.Set

Grava um documento JSON versionado no herdr-core usando controle otimista de versão. Não repete automaticamente em caso de falha.

**Quando usar:** Use para salvar estado compartilhado entre agentes garantindo que ninguém sobrescreva alterações concorrentes.

**Rota da API:** Chamada JSON-RPC 2.0 'doc.set' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *DocumentsService) Set(ctx context.Context, name string, value any, version uint64, opts *DocSetOptions) (DocSetResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `name` | `string` | Sim | Nome do documento a gravar. |
| `value` | `any` | Sim | Valor Go serializável em JSON a armazenar no documento. |
| `version` | `uint64` | Sim | Versão esperada do documento (0 para criar novo; número atual de Documents.Get para atualizar). |
| `opts.On` | `*string` | Não | Nome da máquina remota onde gravar o documento; vazio grava no core local. |

**Retorno:** `(DocSetResult, error)`. Nova versão gravada do documento (DocSetResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Version` | `uint64` | Nova versão atribuída ao documento após a gravação. |

**Erros para tratar:**

- `ErrConflict`: Outro cliente atualizou o documento antes. Chame Documents.Get para ler a versão mais recente e reaplicar sua mudança.
- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
res, err := client.Documents.Set(ctx, "config-workspace", map[string]string{"tema": "escuro"}, 0, nil)
if err != nil {
	return err
}
fmt.Println(res.Version)
```

## Events

Assinatura em tempo real de eventos de terminais, documentos e etiquetas com suporte a reconexão.

### Events.Subscribe

Abre uma assinatura contínua de eventos em tempo real do herdr-core com filtros por terminal, filhos, documentos ou etiquetas.

**Quando usar:** Use para reagir imediatamente a mudanças de estado de terminais, encerramentos ou atualizações de documentos.

**Rota da API:** Assinatura JSON-RPC 2.0 'events.subscribe' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *EventsService) Subscribe(ctx context.Context, params SubscribeParams, opts ...SubscribeOption) iter.Seq2[Event, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `params.Terminal` | `*string` | Não | Restringe eventos a um terminal específico. |
| `params.ChildrenOf` | `*string` | Não | Recebe eventos dos terminais filhos do endereço informado. |
| `params.Labels` | `map[string]string` | Não | Filtra eventos apenas de terminais que possuam estas etiquetas. |
| `params.Docs` | `[]string` | Não | Lista de nomes de documentos monitorados para alterações. |
| `opts` | `...SubscribeOption` | Não | Opções funcionais opcionais para ajustar o comportamento da operação. |

**Retorno:** `iter.Seq2[Event, error]`. Iterador Go (iter.Seq2[Event, error]) que entrega cada evento até o contexto ser cancelado ou ocorrer erro.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
term := "t1"
for ev, err := range client.Events.Subscribe(ctx, herdrcore.SubscribeParams{Terminal: &term}, herdrcore.WithReconnect(true)) {
	if err != nil {
		return err
	}
	fmt.Println(ev.Method)
	break
}
```

## Files

Leitura, gravação e edição controlada de arquivos de texto na máquina local ou remota via herdr-core.

### Files.Edit

Aplica substituições exatas de texto (old por new) em um arquivo no host alvo. Atenção: modifica o arquivo no disco e não repete automaticamente.

**Quando usar:** Use para fazer edições cirúrgicas em arquivos de texto sem reenviar o arquivo inteiro.

**Rota da API:** Chamada JSON-RPC 2.0 'file.edit' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *FilesService) Edit(ctx context.Context, path string, edits []FileEdit, opts *FileEditOptions) (FileResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `path` | `string` | Sim | Caminho do arquivo a editar. |
| `edits.Old` | `string` | Sim | Trecho exato atual que deve existir no arquivo. |
| `edits.New` | `string` | Sim | Novo texto que substituirá o trecho encontrado. |
| `opts.Cwd` | `*string` | Não | Diretório base usado para resolver caminhos relativos. |
| `opts.On` | `*string` | Não | Nome da máquina remota alvo; vazio edita na máquina local. |

**Retorno:** `(FileResult, error)`. Caminho editado e tamanho resultante em bytes (FileResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Path` | `string` | Caminho efetivo do arquivo gravado ou editado. |
| `Bytes` | `uint64` | Quantidade de bytes gravados no arquivo. |

**Erros para tratar:**

- `ErrEditFailed`: O trecho informado em Old não foi encontrado. Releia o arquivo com Files.Read antes de tentar de novo.
- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
res, err := client.Files.Edit(ctx, "config.toml", []herdrcore.FileEdit{{Old: "debug = false", New: "debug = true"}}, nil)
if err != nil {
	return err
}
fmt.Println(res.Path, res.Bytes)
```

### Files.Read

Lê linhas de um arquivo de texto na máquina local ou remota através do herdr-core.

**Quando usar:** Use para inspecionar arquivos no host alvo com paginação por offset e limite de linhas.

**Rota da API:** Chamada JSON-RPC 2.0 'file.read' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *FilesService) Read(ctx context.Context, path string, opts *FileReadOptions) (FileReadResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `path` | `string` | Sim | Caminho do arquivo a ler (relativo a Cwd ou absoluto). |
| `opts.Cwd` | `*string` | Não | Diretório base para resolver caminhos relativos. |
| `opts.Offset` | `*uint64` | Não | Linha inicial (base 1) a partir da qual iniciar a leitura. |
| `opts.Limit` | `*uint64` | Não | Quantidade máxima de linhas a devolver. |
| `opts.On` | `*string` | Não | Nome da máquina remota alvo; vazio lê na máquina local. |

**Retorno:** `(FileReadResult, error)`. Conteúdo textual e faixa de linhas lida (FileReadResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Text` | `string` | Conteúdo textual das linhas lidas. |
| `First` | `uint64` | Número da primeira linha incluída em Text. |
| `Last` | `uint64` | Número da última linha incluída em Text. |
| `Lines` | `uint64` | Total de linhas do arquivo completo. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
lim := uint64(50)
res, err := client.Files.Read(ctx, "README.md", &herdrcore.FileReadOptions{Limit: &lim})
if err != nil {
	return err
}
fmt.Println(res.First, res.Last, len(res.Text))
```

### Files.Write

Grava ou sobrescreve um arquivo na máquina alvo via herdr-core. Atenção: altera arquivos reais no disco alvo e não repete automaticamente em falha.

**Quando usar:** Use para criar ou substituir o conteúdo completo de um arquivo no host alvo.

**Rota da API:** Chamada JSON-RPC 2.0 'file.write' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *FilesService) Write(ctx context.Context, path string, data []byte, opts *FileWriteOptions) (FileResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `path` | `string` | Sim | Caminho do arquivo de destino. |
| `data` | `[]byte` | Sim | Conteúdo em bytes a gravar no arquivo (respeitando MaxFileBytes). |
| `opts.Cwd` | `*string` | Não | Diretório base para resolver caminhos relativos. |
| `opts.On` | `*string` | Não | Nome da máquina remota alvo; vazio grava na máquina local. |

**Retorno:** `(FileResult, error)`. Caminho gravado e quantidade de bytes escritos (FileResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Path` | `string` | Caminho efetivo do arquivo gravado ou editado. |
| `Bytes` | `uint64` | Quantidade de bytes gravados no arquivo. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
res, err := client.Files.Write(ctx, "notas.txt", []byte("ola mundo\n"), nil)
if err != nil {
	return err
}
fmt.Println(res.Path, res.Bytes)
```

## Machines

Cadastro, conexão, listagem, renomeação, remoção de máquinas remotas e execução direta de comandos sem terminal.

### Machines.Add

Cadastra uma nova máquina remota no herdr-core. Não repete automaticamente em falha.

**Quando usar:** Use para registrar um servidor remoto acessível por SSH ou outro transporte suportado.

**Rota da API:** Chamada JSON-RPC 2.0 'machine.add' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *MachinesService) Add(ctx context.Context, opts *MachineAddOptions) (Machine, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `opts.Target` | `*string` | Não | Destino de conexão (como usuario@host). |
| `opts.Name` | `*string` | Não | Nome amigável único para referenciar a máquina. |
| `opts.Session` | `*string` | Não | Nome opcional da sessão remota do herdr-core. |
| `opts.Temporary` | `*bool` | Não | Quando true, registra a máquina apenas temporariamente. |
| `opts.Via` | `*string` | Não | Transporte usado para conexão (como ssh). |

**Retorno:** `(Machine, error)`. Metadados da máquina cadastrada (Machine).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Name` | `string` | Nome amigável da máquina. |
| `Target` | `string` | Endereço de conexão (como usuario@host). |
| `ID` | `string` | Identificador único da máquina no core. |
| `Host` | `string` | Nome de host resolvido da máquina remota. |
| `Version` | `string` | Versão do herdr-core instalada na máquina remota. |
| `Session` | `*string` | Nome da sessão do herdr-core na máquina remota. |
| `Temporary` | `bool` | Indica se o cadastro é temporário. |
| `Via` | `bool` | Meio ou transporte usado para alcançar a máquina. |
| `KeepsRunningAfterLogout` | `*bool` | Indica se o core remoto continua rodando após logout. |
| `LogoutLingerUser` | `*string` | Usuário com linger habilitado na máquina remota. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
nome, alvo := "staging", "deploy@example.com"
m, err := client.Machines.Add(ctx, &herdrcore.MachineAddOptions{Name: &nome, Target: &alvo})
if err != nil {
	return err
}
fmt.Println(m.ID, m.Name)
```

### Machines.Connect

Inicia ou força a conexão do herdr-core com uma máquina remota cadastrada. Não repete automaticamente.

**Quando usar:** Use para conectar sob demanda a uma máquina listada como desconectada.

**Rota da API:** Chamada JSON-RPC 2.0 'machine.connect' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *MachinesService) Connect(ctx context.Context, machine string) (MachineView, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `machine` | `string` | Sim | Nome ou identificador da máquina cadastrada. |

**Retorno:** `(MachineView, error)`. Visão atualizada do estado de conexão da máquina (MachineView).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Name` | `string` | Nome amigável da máquina. |
| `Target` | `string` | Endereço de destino configurado. |
| `ID` | `string` | Identificador único da máquina. |
| `Host` | `string` | Hostname reportado pela máquina. |
| `Version` | `string` | Versão do herdr-core remoto. |
| `State` | `MachineState` | Estado atual de conectividade da máquina. |
| `Session` | `*string` | Sessão do herdr-core na máquina remota. |
| `SinceMS` | `*uint64` | Timestamp em milissegundos de quando entrou no estado atual. |
| `Temporary` | `bool` | Indica se o cadastro é temporário. |
| `Via` | `bool` | Transporte usado na conexão. |
| `Why` | `*string` | Motivo textual quando a máquina não está conectada. |
| `KeepsRunningAfterLogout` | `*bool` | Indica se o daemon remoto persiste após logout. |
| `LogoutLingerUser` | `*string` | Usuário com linger ativo na máquina remota. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
view, err := client.Machines.Connect(ctx, "staging")
if err != nil {
	return err
}
fmt.Println(view.Name, view.State)
```

### Machines.Exec

Executa um comando diretamente na máquina local ou remota sem abrir um terminal interativo. Atenção: roda processos reais no host alvo e nunca repete automaticamente.

**Quando usar:** Use para comandos pontuais (como consultas de status ou scripts rápidos) capturando stdout, stderr e código de saída.

**Rota da API:** Chamada JSON-RPC 2.0 'machine.exec' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *MachinesService) Exec(ctx context.Context, argv []string, opts *ExecOptions) (ExecResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `argv` | `[]string` | Sim | Lista de argumentos do comando, começando pelo executável. |
| `opts.Cwd` | `*string` | Não | Diretório de trabalho inicial do processo. |
| `opts.Env` | `map[string]string` | Não | Variáveis de ambiente extras aplicadas ao processo. |
| `opts.Input` | `[]byte` | Não | Dados enviados para a entrada padrão (stdin) do comando. |
| `opts.On` | `*string` | Não | Nome da máquina remota onde executar o comando; vazio executa localmente. |
| `opts.Timeout` | `*time.Duration` | Não | Tempo máximo de execução permitido antes de encerrar o comando. |

**Retorno:** `(ExecResult, error)`. Código de saída, stdout, stderr, duração e sinalizadores de timeout ou truncamento (ExecResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Code` | `*int32` | Código numérico de saída retornado pelo processo. |
| `Signal` | `*int32` | Nome do sinal que encerrou o processo, quando finalizado por sinal. |
| `Stdout` | `[]byte` | Saída padrão capturada do comando. |
| `Stderr` | `[]byte` | Saída de erro capturada do comando. |
| `Truncated` | `bool` | Indica se stdout ou stderr foi truncado por limite de tamanho. |
| `TimedOut` | `bool` | Indica se o comando foi encerrado por exceder o limite de tempo. |
| `MS` | `uint64` | Tempo total de execução em milissegundos. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
prazo := 5 * time.Second
res, err := client.Machines.Exec(ctx, []string{"echo", "ok"}, &herdrcore.ExecOptions{Timeout: &prazo})
if err != nil {
	return err
}
fmt.Println(res.Code, res.Stdout)
```

### Machines.List

Lista todas as máquinas remotas cadastradas no herdr-core e seu estado atual de conexão.

**Quando usar:** Use para verificar quais máquinas estão disponíveis e conectadas antes de rodar comandos remotos.

**Rota da API:** Chamada JSON-RPC 2.0 'machine.list' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *MachinesService) List(ctx context.Context) (MachineListResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |

**Retorno:** `(MachineListResult, error)`. Lista de visões de máquinas com estado de conexão (MachineListResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Machines` | `[]MachineView` | Visões de todas as máquinas cadastradas com estado de conexão. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
res, err := client.Machines.List(ctx)
if err != nil {
	return err
}
fmt.Println(len(res.Machines))
```

### Machines.Remove

Remove o cadastro de uma máquina remota do herdr-core. Atenção: ação irreversível que desvincula a máquina do core. Nunca repete automaticamente.

**Quando usar:** Use para limpar máquinas desativadas do registro.

**Rota da API:** Chamada JSON-RPC 2.0 'machine.rm' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *MachinesService) Remove(ctx context.Context, machine string) (RemoveResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `machine` | `string` | Sim | Nome ou identificador da máquina a remover. |

**Retorno:** `(RemoveResult, error)`. Confirmação da remoção (RemoveResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Removed` | `string` | Indica se o recurso foi removido com sucesso. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
res, err := client.Machines.Remove(ctx, "homologacao")
if err != nil {
	return err
}
fmt.Println(res.Removed)
```

### Machines.Rename

Renomeia uma máquina remota já cadastrada no herdr-core. Não repete automaticamente.

**Quando usar:** Use para padronizar apelidos de máquinas sem perder o cadastro existente.

**Rota da API:** Chamada JSON-RPC 2.0 'machine.rename' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *MachinesService) Rename(ctx context.Context, machine, newName string) (Machine, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `machine` | `string` | Sim | Nome atual ou identificador da máquina. |
| `newName` | `string` | Sim | Novo nome desejado para a máquina. |

**Retorno:** `(Machine, error)`. Metadados atualizados da máquina (Machine).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Name` | `string` | Nome amigável da máquina. |
| `Target` | `string` | Endereço de conexão (como usuario@host). |
| `ID` | `string` | Identificador único da máquina no core. |
| `Host` | `string` | Nome de host resolvido da máquina remota. |
| `Version` | `string` | Versão do herdr-core instalada na máquina remota. |
| `Session` | `*string` | Nome da sessão do herdr-core na máquina remota. |
| `Temporary` | `bool` | Indica se o cadastro é temporário. |
| `Via` | `bool` | Meio ou transporte usado para alcançar a máquina. |
| `KeepsRunningAfterLogout` | `*bool` | Indica se o core remoto continua rodando após logout. |
| `LogoutLingerUser` | `*string` | Usuário com linger habilitado na máquina remota. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
m, err := client.Machines.Rename(ctx, "staging", "homologacao")
if err != nil {
	return err
}
fmt.Println(m.Name)
```

## Server

Consulta de status operacional, reinício e encerramento controlado do daemon herdr-core.

### Server.Restart

Solicita o reinício do daemon herdr-core. Atenção: interrompe e reinicia o servidor em execução (afetando sessões ativas) e nunca repete automaticamente.

**Quando usar:** Use apenas em manutenção planejada ou após atualização do binário do core.

**Rota da API:** Chamada JSON-RPC 2.0 'server.restart' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *ServerService) Restart(ctx context.Context, opts *RestartOptions) (StopResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `opts.Environment` | `map[string]string` | Não | Variáveis de ambiente opcionais aplicadas ao processo reiniciado. |

**Retorno:** `(StopResult, error)`. Confirmação do pedido de reinício (StopResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Stopped` | `bool` | Indica se o daemon aceitou o pedido de parada ou reinício. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
res, err := client.Server.Restart(ctx, &herdrcore.RestartOptions{})
if err != nil {
	return err
}
fmt.Println(res.Stopped)
```

### Server.Status

Consulta o estado operacional do daemon herdr-core, incluindo PID, tempo de atividade, versão e contagem de terminais.

**Quando usar:** Use para monitoramento de saúde ou para verificar quantos terminais ativos e encerrados existem no servidor.

**Rota da API:** Chamada JSON-RPC 2.0 'server.status' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *ServerService) Status(ctx context.Context) (ServerStatus, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |

**Retorno:** `(ServerStatus, error)`. Estado completo do servidor herdr-core (ServerStatus).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Core` | `CoreInfo` | Identificação da instância do core. |
| `Version` | `string` | Versão do binário herdr-core em execução. |
| `PID` | `uint32` | PID do processo principal do servidor. |
| `UptimeMS` | `uint64` | Tempo de atividade do daemon em milissegundos. |
| `Holder` | `*HolderInfo` | Informações do holder atual. |
| `Holders` | `[]HolderInfo` | Lista de todos os holders registrados. |
| `Live` | `uint64` | Quantidade de terminais atualmente em execução. |
| `Finished` | `uint64` | Quantidade de terminais já encerrados mantidos em memória. |
| `InstalledBy` | `*string` | Origem ou método de instalação reportado pelo core. |
| `KeepsRunningAfterLogout` | `*bool` | Indica se o daemon continua rodando após logout. |
| `LogoutLingerUser` | `*string` | Usuário configurado com linger para o daemon. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
st, err := client.Server.Status(ctx)
if err != nil {
	return err
}
fmt.Println(st.Version, st.Live)
```

### Server.Stop

Solicita o encerramento completo do daemon herdr-core. Atenção: encerra o servidor e todos os terminais gerenciados por ele; nunca repete automaticamente.

**Quando usar:** Use apenas para desligamento explícito do daemon em testes isolados ou manutenção.

**Rota da API:** Chamada JSON-RPC 2.0 'server.stop' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *ServerService) Stop(ctx context.Context) (StopResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |

**Retorno:** `(StopResult, error)`. Confirmação do encerramento (StopResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Stopped` | `bool` | Indica se o daemon aceitou o pedido de parada ou reinício. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
res, err := client.Server.Stop(ctx)
if err != nil {
	return err
}
fmt.Println(res.Stopped)
```

## Templates

Listagem dos templates de execução configurados no servidor herdr-core.

### Templates.List

Lista os templates de terminal configurados no herdr-core, com nome, comando e descrição.

**Quando usar:** Use para descobrir os templates disponíveis antes de criar terminais com Terminals.Run.

**Rota da API:** Chamada JSON-RPC 2.0 'templates.list' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TemplatesService) List(ctx context.Context) (TemplatesResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |

**Retorno:** `(TemplatesResult, error)`. Lista de templates encontrados no core (TemplatesResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Templates` | `[]TemplateInfo` | Templates configurados no daemon herdr-core. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
res, err := client.Templates.List(ctx)
if err != nil {
	return err
}
fmt.Println(len(res.Templates))
```

## Terminals

Criação, envio de texto e teclas, leitura de tela e histórico, espera de saída, attach binário, upload de arquivos, etiquetas e encerramento de terminais.

### Terminals.Attach

Abre uma sessão interativa binária (attach) conectada à tela ao vivo de um terminal, com controle de fluxo e redimensionamento.

**Quando usar:** Use para acoplar um emulador de terminal ou consumidor ao vivo ao fluxo de entrada e saída do terminal.

**Rota da API:** Sessão binária enquadrada 'terminal.attach' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) Attach(ctx context.Context, params AttachParams, opts ...AttachOption) (*AttachSession, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `params.Terminal` | `string` | Sim | Endereço ou nome do terminal ao qual conectar. |
| `params.Cols` | `uint16` | Sim | Largura inicial do terminal em colunas. |
| `params.Rows` | `uint16` | Sim | Altura inicial do terminal em linhas. |
| `params.Caller` | `*string` | Não | Identificador opcional do terminal chamador. |
| `params.Display.BG` | `*string` | Não | Cor de fundo padrão (background). |
| `params.Display.Cell` | `*[2]uint32` | Não | Dimensões da célula de caractere em pixels, quando conhecido. |
| `params.Display.Cursor` | `*string` | Não | Cor ou estilo do cursor. |
| `params.Display.FG` | `*string` | Não | Cor de texto padrão (foreground). |
| `params.History` | `*uint` | Não | Indica se o servidor deve enviar o histórico recente ao anexar. |
| `params.Observe` | `*bool` | Não | Quando true, conecta apenas em modo observação sem enviar entrada. |
| `params.ResizeNotifications` | `*bool` | Não | Habilita notificações de redimensionamento da janela. |
| `params.Resumed` | `*bool` | Não | Indica retomada de uma sessão de attach anterior. |
| `params.SizeControl` | `*bool` | Não | Define se esta conexão pode controlar o tamanho do terminal. |
| `opts` | `...AttachOption` | Não | Opções funcionais opcionais para ajustar o comportamento da operação. |

**Retorno:** `(*AttachSession, error)`. Ponteiro para AttachSession para ler frames, enviar bytes e redimensionar a janela.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sess, err := client.Terminals.Attach(ctx, herdrcore.AttachParams{Terminal: "t1", Cols: 120, Rows: 40})
if err != nil {
	return err
}
fmt.Println(sess != nil)
```

### Terminals.Get

Consulta os detalhes completos de um terminal específico pelo endereço ou nome.

**Quando usar:** Use para verificar PID, estado, status, etiquetas, diretório e processo em primeiro plano de um terminal.

**Rota da API:** Chamada JSON-RPC 2.0 'terminal.get' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) Get(ctx context.Context, terminal string, opts *GetOptions) (Terminal, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `terminal` | `string` | Sim | Endereço ou nome do terminal no herdr-core. |
| `opts.Caller` | `*string` | Não | Identificador opcional do terminal chamador. |

**Retorno:** `(Terminal, error)`. Metadados completos do terminal (Terminal).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Address` | `string` | Endereço curto único do terminal (por exemplo, t1). |
| `Name` | `*string` | Nome amigável atribuído ao terminal. |
| `Labels` | `map[string]string` | Etiquetas chave-valor associadas ao terminal. |
| `Argv` | `[]string` | Argumentos usados para iniciar o terminal. |
| `Cwd` | `string` | Diretório de trabalho do terminal. |
| `State` | `TerminalState` | Indica se o terminal está ativo (live) ou encerrado (finished). |
| `CreatedMS` | `uint64` | Instante de criação do terminal em milissegundos. |
| `FinishedMS` | `*uint64` | Instante de encerramento em milissegundos, quando finalizado. |
| `ExitCode` | `*int32` | Código numérico de saída do processo, quando encerrado. |
| `Signal` | `*int32` | Sinal que encerrou o processo, quando finalizado por sinal. |
| `Reason` | `*TerminalReason` | Motivo do encerramento quando o terminal já terminou. |
| `PID` | `*uint32` | PID do processo principal do terminal. |
| `Parent` | `*string` | Endereço do terminal pai, quando existe. |
| `Notify` | `bool` | Configuração de notificações do terminal. |
| `DieWithParent` | `bool` | Indica se o terminal encerra junto com o pai. |
| `Keep` | `bool` | Indica se o terminal é preservado após terminar. |
| `RemoveOnExit` | `bool` | Indica se o terminal é removido automaticamente ao sair. |
| `Screen` | `ScreenQuality` | Qualidade da captura de tela disponível para este terminal. |
| `Cols` | `uint16` | Largura atual do terminal em colunas. |
| `Rows` | `uint16` | Altura atual do terminal em linhas. |
| `Title` | `string` | Título atual da janela ou aba reportado pelo processo. |
| `Identity` | `string` | Identificação do aplicativo ou agente reconhecido no terminal. |
| `Template` | `*string` | Nome do template usado para criar o terminal, se houver. |
| `Foreground` | `*Foreground` | Dados do processo atualmente em primeiro plano. |
| `Status` | `*Status` | Estado estruturado reportado pelo agente ou aplicativo. |
| `StatusMS` | `*uint64` | Instante da última atualização de status em milissegundos. |
| `Records` | `map[string]Status` | Indica se o terminal grava histórico estruturado de eventos. |
| `Reported` | `bool` | Metadados adicionais reportados pelo processo. |
| `Turn` | `uint64` | Contador de turnos de interação no terminal. |
| `FirstMessage` | `*FirstMessage` | Estado da entrega da primeira mensagem enviada ao terminal. |
| `Submit` | `*string` | Sequência configurada para submeter texto enviado ao terminal. |
| `Stop` | `*string` | Sequência ou estratégia configurada para interromper o processo. |
| `PasteGapMS` | `*uint64` | Intervalo em milissegundos usado ao colar texto no terminal. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
term, err := client.Terminals.Get(ctx, "t1", nil)
if err != nil {
	return err
}
fmt.Println(term.Address, term.State)
```

### Terminals.Interrupt

Tenta interromper o trabalho em andamento em um terminal (enviando sinal/tecla de interrupção) e aguarda o desfecho. Não repete automaticamente.

**Quando usar:** Use para cancelar um comando travado sem matar imediatamente o processo principal do terminal.

**Rota da API:** Chamada JSON-RPC 2.0 'terminal.interrupt' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) Interrupt(ctx context.Context, terminal string, opts *InterruptOptions) (InterruptResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `terminal` | `string` | Sim | Endereço ou nome do terminal a interromper. |
| `opts.Timeout` | `*time.Duration` | Não | Tempo máximo para aguardar o terminal parar após o sinal de interrupção. |

**Retorno:** `(InterruptResult, error)`. Tecla enviada e desfecho observado da interrupção (InterruptResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Key` | `string` | Tecla ou sinal efetivamente enviado para interromper. |
| `Outcome` | `InterruptOutcome` | Desfecho observado após a tentativa de interrupção. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
prazo := 5 * time.Second
res, err := client.Terminals.Interrupt(ctx, "t1", &herdrcore.InterruptOptions{Timeout: &prazo})
if err != nil {
	return err
}
fmt.Println(res.Outcome)
```

### Terminals.Keep

Marca ou desmarca um terminal para ser mantido após encerrar, evitando remoção automática. Não repete automaticamente.

**Quando usar:** Use quando quiser preservar o histórico de um terminal mesmo depois que o processo terminar.

**Rota da API:** Chamada JSON-RPC 2.0 'terminal.keep' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) Keep(ctx context.Context, terminal string, keep bool) (Terminal, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `terminal` | `string` | Sim | Endereço ou nome do terminal. |
| `keep` | `bool` | Sim | Quando true, preserva o terminal após encerrar; quando false, libera o descarte normal. |

**Retorno:** `(Terminal, error)`. Metadados atualizados do terminal (Terminal).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Address` | `string` | Endereço curto único do terminal (por exemplo, t1). |
| `Name` | `*string` | Nome amigável atribuído ao terminal. |
| `Labels` | `map[string]string` | Etiquetas chave-valor associadas ao terminal. |
| `Argv` | `[]string` | Argumentos usados para iniciar o terminal. |
| `Cwd` | `string` | Diretório de trabalho do terminal. |
| `State` | `TerminalState` | Indica se o terminal está ativo (live) ou encerrado (finished). |
| `CreatedMS` | `uint64` | Instante de criação do terminal em milissegundos. |
| `FinishedMS` | `*uint64` | Instante de encerramento em milissegundos, quando finalizado. |
| `ExitCode` | `*int32` | Código numérico de saída do processo, quando encerrado. |
| `Signal` | `*int32` | Sinal que encerrou o processo, quando finalizado por sinal. |
| `Reason` | `*TerminalReason` | Motivo do encerramento quando o terminal já terminou. |
| `PID` | `*uint32` | PID do processo principal do terminal. |
| `Parent` | `*string` | Endereço do terminal pai, quando existe. |
| `Notify` | `bool` | Configuração de notificações do terminal. |
| `DieWithParent` | `bool` | Indica se o terminal encerra junto com o pai. |
| `Keep` | `bool` | Indica se o terminal é preservado após terminar. |
| `RemoveOnExit` | `bool` | Indica se o terminal é removido automaticamente ao sair. |
| `Screen` | `ScreenQuality` | Qualidade da captura de tela disponível para este terminal. |
| `Cols` | `uint16` | Largura atual do terminal em colunas. |
| `Rows` | `uint16` | Altura atual do terminal em linhas. |
| `Title` | `string` | Título atual da janela ou aba reportado pelo processo. |
| `Identity` | `string` | Identificação do aplicativo ou agente reconhecido no terminal. |
| `Template` | `*string` | Nome do template usado para criar o terminal, se houver. |
| `Foreground` | `*Foreground` | Dados do processo atualmente em primeiro plano. |
| `Status` | `*Status` | Estado estruturado reportado pelo agente ou aplicativo. |
| `StatusMS` | `*uint64` | Instante da última atualização de status em milissegundos. |
| `Records` | `map[string]Status` | Indica se o terminal grava histórico estruturado de eventos. |
| `Reported` | `bool` | Metadados adicionais reportados pelo processo. |
| `Turn` | `uint64` | Contador de turnos de interação no terminal. |
| `FirstMessage` | `*FirstMessage` | Estado da entrega da primeira mensagem enviada ao terminal. |
| `Submit` | `*string` | Sequência configurada para submeter texto enviado ao terminal. |
| `Stop` | `*string` | Sequência ou estratégia configurada para interromper o processo. |
| `PasteGapMS` | `*uint64` | Intervalo em milissegundos usado ao colar texto no terminal. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
term, err := client.Terminals.Keep(ctx, "t1", true)
if err != nil {
	return err
}
fmt.Println(term.Address, term.Keep)
```

### Terminals.Keys

Envia uma sequência de teclas especiais ou atalhos (como Enter, Escape ou Ctrl+C) para um terminal. Não repete automaticamente.

**Quando usar:** Use para interagir com interfaces de terminal (TUIs), menus ou diálogos que exigem teclas de controle.

**Rota da API:** Chamada JSON-RPC 2.0 'terminal.keys' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) Keys(ctx context.Context, terminal string, keys []string, opts *KeysOptions) (KeysResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `terminal` | `string` | Sim | Endereço ou nome do terminal de destino. |
| `keys` | `[]string` | Sim | Lista ordenada de nomes de teclas a enviar. |
| `opts.Caller` | `*string` | Não | Identificador opcional do terminal chamador. |

**Retorno:** `(KeysResult, error)`. Status atualizado e turno resultante do terminal (KeysResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Turn` | `uint64` | Número do turno após o envio das teclas. |
| `Status` | `*string` | Estado reportado pelo terminal após processar as teclas. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
res, err := client.Terminals.Keys(ctx, "t1", []string{"Enter"}, nil)
if err != nil {
	return err
}
fmt.Println(res.Turn)
```

### Terminals.Kill

Encerra forçadamente o processo em execução em um terminal. Atenção: interrompe imediatamente o processo em andamento e nunca repete automaticamente.

**Quando usar:** Use quando precisar finalizar um terminal que não respondeu à interrupção.

**Rota da API:** Chamada JSON-RPC 2.0 'terminal.kill' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) Kill(ctx context.Context, terminal string, opts *KillOptions) (Terminal, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `terminal` | `string` | Sim | Endereço ou nome do terminal a encerrar. |
| `opts.Caller` | `*string` | Não | Identificador opcional do terminal chamador. |

**Retorno:** `(Terminal, error)`. Estado final do terminal após o encerramento (Terminal).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Address` | `string` | Endereço curto único do terminal (por exemplo, t1). |
| `Name` | `*string` | Nome amigável atribuído ao terminal. |
| `Labels` | `map[string]string` | Etiquetas chave-valor associadas ao terminal. |
| `Argv` | `[]string` | Argumentos usados para iniciar o terminal. |
| `Cwd` | `string` | Diretório de trabalho do terminal. |
| `State` | `TerminalState` | Indica se o terminal está ativo (live) ou encerrado (finished). |
| `CreatedMS` | `uint64` | Instante de criação do terminal em milissegundos. |
| `FinishedMS` | `*uint64` | Instante de encerramento em milissegundos, quando finalizado. |
| `ExitCode` | `*int32` | Código numérico de saída do processo, quando encerrado. |
| `Signal` | `*int32` | Sinal que encerrou o processo, quando finalizado por sinal. |
| `Reason` | `*TerminalReason` | Motivo do encerramento quando o terminal já terminou. |
| `PID` | `*uint32` | PID do processo principal do terminal. |
| `Parent` | `*string` | Endereço do terminal pai, quando existe. |
| `Notify` | `bool` | Configuração de notificações do terminal. |
| `DieWithParent` | `bool` | Indica se o terminal encerra junto com o pai. |
| `Keep` | `bool` | Indica se o terminal é preservado após terminar. |
| `RemoveOnExit` | `bool` | Indica se o terminal é removido automaticamente ao sair. |
| `Screen` | `ScreenQuality` | Qualidade da captura de tela disponível para este terminal. |
| `Cols` | `uint16` | Largura atual do terminal em colunas. |
| `Rows` | `uint16` | Altura atual do terminal em linhas. |
| `Title` | `string` | Título atual da janela ou aba reportado pelo processo. |
| `Identity` | `string` | Identificação do aplicativo ou agente reconhecido no terminal. |
| `Template` | `*string` | Nome do template usado para criar o terminal, se houver. |
| `Foreground` | `*Foreground` | Dados do processo atualmente em primeiro plano. |
| `Status` | `*Status` | Estado estruturado reportado pelo agente ou aplicativo. |
| `StatusMS` | `*uint64` | Instante da última atualização de status em milissegundos. |
| `Records` | `map[string]Status` | Indica se o terminal grava histórico estruturado de eventos. |
| `Reported` | `bool` | Metadados adicionais reportados pelo processo. |
| `Turn` | `uint64` | Contador de turnos de interação no terminal. |
| `FirstMessage` | `*FirstMessage` | Estado da entrega da primeira mensagem enviada ao terminal. |
| `Submit` | `*string` | Sequência configurada para submeter texto enviado ao terminal. |
| `Stop` | `*string` | Sequência ou estratégia configurada para interromper o processo. |
| `PasteGapMS` | `*uint64` | Intervalo em milissegundos usado ao colar texto no terminal. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
term, err := client.Terminals.Kill(ctx, "t1", nil)
if err != nil {
	return err
}
fmt.Println(term.Address, term.State)
```

### Terminals.Label

Define ou atualiza etiquetas chave-valor em um terminal para organização e filtros. Não repete automaticamente.

**Quando usar:** Use para vincular metadados (como tarefa, projeto ou aba) ao terminal.

**Rota da API:** Chamada JSON-RPC 2.0 'terminal.label' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) Label(ctx context.Context, terminal string, labels map[string]string) (Terminal, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `terminal` | `string` | Sim | Endereço ou nome do terminal. |
| `labels` | `map[string]string` | Sim | Mapa de etiquetas chave-valor a gravar no terminal. |

**Retorno:** `(Terminal, error)`. Metadados atualizados do terminal (Terminal).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Address` | `string` | Endereço curto único do terminal (por exemplo, t1). |
| `Name` | `*string` | Nome amigável atribuído ao terminal. |
| `Labels` | `map[string]string` | Etiquetas chave-valor associadas ao terminal. |
| `Argv` | `[]string` | Argumentos usados para iniciar o terminal. |
| `Cwd` | `string` | Diretório de trabalho do terminal. |
| `State` | `TerminalState` | Indica se o terminal está ativo (live) ou encerrado (finished). |
| `CreatedMS` | `uint64` | Instante de criação do terminal em milissegundos. |
| `FinishedMS` | `*uint64` | Instante de encerramento em milissegundos, quando finalizado. |
| `ExitCode` | `*int32` | Código numérico de saída do processo, quando encerrado. |
| `Signal` | `*int32` | Sinal que encerrou o processo, quando finalizado por sinal. |
| `Reason` | `*TerminalReason` | Motivo do encerramento quando o terminal já terminou. |
| `PID` | `*uint32` | PID do processo principal do terminal. |
| `Parent` | `*string` | Endereço do terminal pai, quando existe. |
| `Notify` | `bool` | Configuração de notificações do terminal. |
| `DieWithParent` | `bool` | Indica se o terminal encerra junto com o pai. |
| `Keep` | `bool` | Indica se o terminal é preservado após terminar. |
| `RemoveOnExit` | `bool` | Indica se o terminal é removido automaticamente ao sair. |
| `Screen` | `ScreenQuality` | Qualidade da captura de tela disponível para este terminal. |
| `Cols` | `uint16` | Largura atual do terminal em colunas. |
| `Rows` | `uint16` | Altura atual do terminal em linhas. |
| `Title` | `string` | Título atual da janela ou aba reportado pelo processo. |
| `Identity` | `string` | Identificação do aplicativo ou agente reconhecido no terminal. |
| `Template` | `*string` | Nome do template usado para criar o terminal, se houver. |
| `Foreground` | `*Foreground` | Dados do processo atualmente em primeiro plano. |
| `Status` | `*Status` | Estado estruturado reportado pelo agente ou aplicativo. |
| `StatusMS` | `*uint64` | Instante da última atualização de status em milissegundos. |
| `Records` | `map[string]Status` | Indica se o terminal grava histórico estruturado de eventos. |
| `Reported` | `bool` | Metadados adicionais reportados pelo processo. |
| `Turn` | `uint64` | Contador de turnos de interação no terminal. |
| `FirstMessage` | `*FirstMessage` | Estado da entrega da primeira mensagem enviada ao terminal. |
| `Submit` | `*string` | Sequência configurada para submeter texto enviado ao terminal. |
| `Stop` | `*string` | Sequência ou estratégia configurada para interromper o processo. |
| `PasteGapMS` | `*uint64` | Intervalo em milissegundos usado ao colar texto no terminal. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
term, err := client.Terminals.Label(ctx, "t1", map[string]string{"papel": "build"})
if err != nil {
	return err
}
fmt.Println(term.Address, len(term.Labels))
```

### Terminals.List

Lista os terminais gerenciados pelo herdr-core, podendo incluir terminais finalizados e filtrar por etiquetas.

**Quando usar:** Use para localizar endereços de terminais ativos, status e máquinas conectadas.

**Rota da API:** Chamada JSON-RPC 2.0 'terminal.list' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) List(ctx context.Context, opts *ListOptions) (ListResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `opts.All` | `*bool` | Não | Quando true, inclui terminais já finalizados além dos ativos. |
| `opts.Labels` | `map[string]string` | Não | Mapa de etiquetas que os terminais precisam possuir para aparecer na lista. |

**Retorno:** `(ListResult, error)`. Lista de terminais, máquinas e quantidade de finalizados ocultos (ListResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Terminals` | `[]Terminal` | Lista de terminais encontrados conforme os filtros. |
| `HiddenFinished` | `uint64` | Quantidade de terminais encerrados ocultados quando All é false. |
| `Machines` | `[]MachineView` | Resumo das máquinas remotas conhecidas pelo core. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
todos := true
res, err := client.Terminals.List(ctx, &herdrcore.ListOptions{All: &todos})
if err != nil {
	return err
}
fmt.Println(len(res.Terminals))
```

### Terminals.OpenUpload

Inicia uma transferência em partes para um terminal, devolvendo um *Upload para enviar blocos e finalizar ou abortar. Não repete automaticamente.

**Quando usar:** Use quando quiser controle explícito sobre cada bloco enviado ou sobre cancelamento de arquivos maiores.

**Rota da API:** Inicia transferência fragmentada JSON-RPC 'terminal.put_begin' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) OpenUpload(ctx context.Context, terminal, name string, totalBytes uint64, opts *UploadOptions) (*Upload, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `terminal` | `string` | Sim | Endereço ou nome do terminal de destino. |
| `name` | `string` | Sim | Nome do arquivo no destino. |
| `totalBytes` | `uint64` | Sim | Tamanho total esperado em bytes (0 quando desconhecido). |
| `opts.TransferID` | `string` | Não | Identificador opcional para rastrear a transferência. |

**Retorno:** `(*Upload, error)`. Ponteiro para Upload pronto para receber chamadas de envio de blocos e finalização.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
up, err := client.Terminals.OpenUpload(ctx, "t1", "pacote.bin", 10, nil)
if err != nil {
	return err
}
fmt.Println(up != nil)
```

### Terminals.Put

Envia um arquivo pequeno em memória diretamente para a pasta de arquivos recebidos de um terminal (até MaxPutBytes). Não repete automaticamente.

**Quando usar:** Use para entregar rapidamente um anexo pequeno para um terminal ou agente.

**Rota da API:** Chamada JSON-RPC 2.0 'terminal.put' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) Put(ctx context.Context, terminal, name string, data []byte) (PutResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `terminal` | `string` | Sim | Endereço ou nome do terminal de destino. |
| `name` | `string` | Sim | Nome do arquivo a criar no destino. |
| `data` | `[]byte` | Sim | Bytes completos do arquivo (limitado a MaxPutBytes). |

**Retorno:** `(PutResult, error)`. Caminho salvo no destino e quantidade de bytes gravados (PutResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Path` | `string` | Caminho do arquivo gravado no host do terminal. |
| `Bytes` | `uint64` | Quantidade total de bytes gravados. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
res, err := client.Terminals.Put(ctx, "t1", "dados.json", []byte("{}"))
if err != nil {
	return err
}
fmt.Println(res.Path, res.Bytes)
```

### Terminals.PutReader

Lê um io.Reader em blocos e envia o arquivo completo para um terminal usando o protocolo fragmentado. Não repete automaticamente.

**Quando usar:** Use para enviar arquivos grandes ou streams sem carregar tudo em memória de uma vez.

**Rota da API:** Executa transferência fragmentada JSON-RPC ('terminal.put_begin', 'put_chunk', 'put_finish') sobre o transporte do herdr-core.

```go
func (s *TerminalsService) PutReader(ctx context.Context, terminal, name string, r io.Reader, opts *PutReaderOptions) (PutResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `terminal` | `string` | Sim | Endereço ou nome do terminal de destino. |
| `name` | `string` | Sim | Nome do arquivo no destino. |
| `r` | `io.Reader` | Sim | Leitor Go (io.Reader) com o conteúdo do arquivo. |
| `opts.Size` | `*uint64` | Não | Tamanho total conhecido em bytes para validação no destino. |
| `opts.ChunkSize` | `int` | Não | Tamanho em bytes de cada bloco enviado (padrão DefaultPutChunkBytes). |
| `opts.TransferID` | `string` | Não | Identificador opcional da transferência. |

**Retorno:** `(PutResult, error)`. Caminho salvo no destino e total de bytes gravados (PutResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Path` | `string` | Caminho do arquivo gravado no host do terminal. |
| `Bytes` | `uint64` | Quantidade total de bytes gravados. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
res, err := client.Terminals.PutReader(ctx, "t1", "arquivo.txt", strings.NewReader("conteudo"), nil)
if err != nil {
	return err
}
fmt.Println(res.Path, res.Bytes)
```

### Terminals.Read

Lê o conteúdo atual da tela ou o histórico recente de linhas de um terminal.

**Quando usar:** Use para inspecionar a saída de um terminal antes de enviar comandos ou responder a prompts.

**Rota da API:** Chamada JSON-RPC 2.0 'terminal.read' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) Read(ctx context.Context, terminal string, opts *ReadOptions) (ReadResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `terminal` | `string` | Sim | Endereço ou nome do terminal a ler. |
| `opts.Lines` | `*uint64` | Não | Quantidade aproximada de linhas recentes desejadas. |
| `opts.Caller` | `*string` | Não | Identificador opcional do terminal chamador. |

**Retorno:** `(ReadResult, error)`. Texto capturado, modo de leitura e indicador de completude (ReadResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Text` | `string` | Conteúdo textual lido do terminal. |
| `Complete` | `bool` | Indica se todo o conteúdo solicitado coube na leitura. |
| `How` | `ReadHow` | Origem usada para montar o texto (tela, histórico ou combinado). |
| `Why` | `*string` | Explicação adicional quando Complete é false. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
linhas := uint64(80)
res, err := client.Terminals.Read(ctx, "t1", &herdrcore.ReadOptions{Lines: &linhas})
if err != nil {
	return err
}
fmt.Println(res.How, len(res.Text))
```

### Terminals.Remove

Remove definitivamente um terminal finalizado do registro do herdr-core. Atenção: apaga o registro e histórico do terminal sem desfazer. Nunca repete automaticamente.

**Quando usar:** Use para limpar terminais encerrados que não precisam mais ser consultados.

**Rota da API:** Chamada JSON-RPC 2.0 'terminal.rm' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) Remove(ctx context.Context, terminal string, opts *RemoveOptions) (RemoveResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `terminal` | `string` | Sim | Endereço ou nome do terminal encerrado a remover. |
| `opts.Caller` | `*string` | Não | Identificador opcional do terminal chamador. |

**Retorno:** `(RemoveResult, error)`. Confirmação da remoção (RemoveResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Removed` | `string` | Indica se o recurso foi removido com sucesso. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
res, err := client.Terminals.Remove(ctx, "t1", nil)
if err != nil {
	return err
}
fmt.Println(res.Removed)
```

### Terminals.Run

Cria e inicia um novo terminal no herdr-core executando o comando ou linha informada. Atenção: inicia um processo real na máquina alvo e nunca repete automaticamente.

**Quando usar:** Use para abrir um shell, agente ou processo interativo monitorado pelo herdr-core.

**Rota da API:** Chamada JSON-RPC 2.0 'terminal.run' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) Run(ctx context.Context, opts *RunOptions) (RunResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `opts.Argv` | `[]string` | Não | Lista de argumentos do processo (executável e parâmetros). |
| `opts.Line` | `*string` | Não | Linha de comando textual executada via shell quando Argv não é usado. |
| `opts.Cwd` | `*string` | Não | Diretório de trabalho inicial do terminal. |
| `opts.Env` | `map[string]string` | Não | Mapa de variáveis de ambiente extras. |
| `opts.Name` | `*string` | Não | Nome amigável opcional do terminal. |
| `opts.Labels` | `map[string]string` | Não | Etiquetas chave-valor iniciais do terminal. |
| `opts.Parent` | `*string` | Não | Endereço do terminal pai para vínculo hierárquico. |
| `opts.Caller` | `*string` | Não | Identificador opcional do terminal chamador. |
| `opts.On` | `*string` | Não | Nome da máquina remota onde abrir o terminal; vazio abre localmente. |
| `opts.Display.BG` | `*string` | Não | Cor de fundo padrão (background). |
| `opts.Display.Cell` | `*[2]uint32` | Não | Dimensões da célula de caractere em pixels, quando conhecido. |
| `opts.Display.Cursor` | `*string` | Não | Cor ou estilo do cursor. |
| `opts.Display.FG` | `*string` | Não | Cor de texto padrão (foreground). |
| `opts.Size.Cols` | `uint16` | Sim | Número inicial de colunas. |
| `opts.Size.Rows` | `uint16` | Sim | Número inicial de linhas. |
| `opts.Keep` | `*bool` | Não | Mantém o registro do terminal após encerrar. |
| `opts.NoNotify` | `*bool` | Não | Suprime notificações automáticas de eventos para este terminal. |
| `opts.NoParent` | `*bool` | Não | Evita associar automaticamente um terminal pai. |
| `opts.OutliveParent` | `*bool` | Não | Mantém este terminal vivo mesmo se o terminal pai encerrar. |
| `opts.DieWithParent` | `*bool` | Não | Encerra este terminal se o terminal pai finalizar. |
| `opts.RemoveOnExit` | `*bool` | Não | Remove automaticamente o registro quando o terminal terminar. |
| `opts.Wait` | `*bool` | Não | Aguarda um evento inicial antes de retornar de Run. |
| `opts.Timeout` | `*time.Duration` | Não | Tempo máximo de espera quando Wait está configurado. |

**Retorno:** `(RunResult, error)`. Saída inicial e eventual resultado de espera do terminal iniciado (RunResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Output` | `*string` | Saída textual inicial capturada, quando aplicável. |
| `Wait` | `*WaitResult` | Resultado da espera inicial quando RunOptions.Wait foi solicitado. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
nome := "build"
res, err := client.Terminals.Run(ctx, &herdrcore.RunOptions{Name: &nome, Argv: []string{"echo", "ok"}})
if err != nil {
	return err
}
fmt.Println(res.Output)
```

### Terminals.Send

Envia texto para um terminal ativo, podendo condicionar o envio ao status atual ou aguardar resposta. Atenção: digita diretamente no processo em execução e nunca repete automaticamente.

**Quando usar:** Use para mandar comandos ou instruções a um terminal ou agente em execução.

**Rota da API:** Chamada JSON-RPC 2.0 'terminal.send' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) Send(ctx context.Context, terminal, text string, opts *SendOptions) (SendResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `terminal` | `string` | Sim | Endereço ou nome do terminal de destino. |
| `text` | `string` | Sim | Texto a enviar ao terminal. |
| `opts.Caller` | `*string` | Não | Identificador opcional do terminal chamador. |
| `opts.Force` | `*bool` | Não | Força o envio mesmo quando o terminal indica estado bloqueado. |
| `opts.If` | `*IdleOrWorking` | Não | Exige que o terminal esteja ocioso ou trabalhando antes de enviar. |
| `opts.Wait` | `*bool` | Não | Aguarda resposta ou mudança de estado após enviar. |
| `opts.Timeout` | `*time.Duration` | Não | Tempo máximo de espera quando Wait está ativo. |

**Retorno:** `(SendResult, error)`. Turno, status e eventual resultado de espera após o envio (SendResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Turn` | `uint64` | Número do turno gerado pelo envio. |
| `Status` | `*string` | Estado reportado pelo terminal após o envio. |
| `Started` | `*bool` | Indica se o terminal começou a processar o texto enviado. |
| `Wait` | `*WaitResult` | Resultado da espera quando SendOptions.Wait foi solicitado. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
cond := herdrcore.IdleOrWorking("idle")
res, err := client.Terminals.Send(ctx, "t1", "echo ok", &herdrcore.SendOptions{If: &cond})
if err != nil {
	return err
}
fmt.Println(res.Turn, res.Started)
```

### Terminals.Wait

Aguarda até que um terminal (ou seus filhos) mude de estado, produza saída, encerre ou atinja o tempo limite.

**Quando usar:** Use para sincronizar automações sem fazer polling manual em loop.

**Rota da API:** Chamada JSON-RPC 2.0 'terminal.wait' sobre o transporte do herdr-core, sem rota HTTP REST.

```go
func (s *TerminalsService) Wait(ctx context.Context, opts *WaitOptions) (WaitResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `opts.Terminal` | `*string` | Não | Endereço ou nome do terminal monitorado. |
| `opts.Caller` | `*string` | Não | Identificador opcional do terminal chamador. |
| `opts.Children` | `*ChildrenMode` | Não | Modo de espera sobre terminais filhos (any ou all). |
| `opts.Output` | `*string` | Não | Aguarda até surgir nova saída no terminal. |
| `opts.Timeout` | `*time.Duration` | Não | Tempo máximo de espera antes de retornar com motivo timeout. |

**Retorno:** `(WaitResult, error)`. Motivo do retorno, status, código de saída e terminal observado (WaitResult).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Terminal` | `string` | Endereço do terminal relacionado ao evento. |
| `Ended` | `bool` | Indica se o terminal já foi encerrado. |
| `Reason` | `WaitReason` | Motivo pelo qual a espera terminou. |
| `Turn` | `uint64` | Número do turno atual no retorno. |
| `Status` | `*string` | Estado estruturado atual do terminal. |
| `ExitCode` | `*int32` | Código de saída quando o terminal terminou. |
| `Signal` | `*int32` | Sinal de encerramento quando finalizado por sinal. |
| `From` | `*string` | Origem do evento ou mensagem observada. |
| `Children` | `[]WaitResult` | Resumo de estado dos terminais filhos, quando monitorados. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
term, prazo := "t1", 10*time.Second
res, err := client.Terminals.Wait(ctx, &herdrcore.WaitOptions{Terminal: &term, Timeout: &prazo})
if err != nil {
	return err
}
fmt.Println(res.Reason, res.Ended)
```

## Upload

Transferência ativa de arquivo em blocos (put_begin, put_chunk, put_finish e put_abort) vinculada a uma conexão binária dedicada com o herdr-core.

### Upload.Abort

Cancela a transferência em andamento no herdr-core (terminal.put_abort) e fecha a conexão dedicada descartando os blocos enviados.

**Quando usar:** Chame quando a leitura da origem falhar no meio do envio e o arquivo não puder ser concluído.

**Rota da API:** Chamada JSON-RPC "terminal.put_abort" na conexão binária dedicada, sem rota HTTP REST.

```go
func (u *Upload) Abort(ctx context.Context) error
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |

**Retorno:** `error`. Erro de transporte ou de protocolo se o cancelamento falhar.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
up, err := client.Terminals.OpenUpload(ctx, "t1", "arquivo.bin", 12, nil)
if err != nil {
	return err
}
defer up.Close()
if err := up.Abort(ctx); err != nil {
	return err
}
```

### Upload.Close

Encerra a conexão dedicada da transferência imediatamente, fazendo o herdr-core descartar qualquer envio inacabado.

**Quando usar:** Use em defer logo após OpenUpload para garantir limpeza de recursos em qualquer caminho de erro.

**Rota da API:** Fecha a conexão binária dedicada da transferência local, sem rota HTTP REST.

```go
func (u *Upload) Close() error
```

**Retorno:** `error`. Erro eventual ao fechar a conexão.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
up, err := client.Terminals.OpenUpload(ctx, "t1", "arquivo.bin", 12, nil)
if err != nil {
	return err
}
defer up.Close()
if err := up.Close(); err != nil {
	return err
}
```

### Upload.Finish

Conclui a transferência (terminal.put_finish) gravando o arquivo atomicamente ao lado do terminal e fechando a conexão dedicada. Não repete sozinha.

**Quando usar:** Chame somente depois que todos os totalBytes declarados tiverem sido confirmados por WriteChunk.

**Rota da API:** Chamada JSON-RPC "terminal.put_finish" na conexão binária dedicada, sem rota HTTP REST.

```go
func (u *Upload) Finish(ctx context.Context) (PutResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |

**Retorno:** `(PutResult, error)`. PutResult contendo o caminho final e o total de bytes gravados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Path` | `string` | Caminho do arquivo gravado no host do terminal. |
| `Bytes` | `uint64` | Quantidade total de bytes gravados. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
up, err := client.Terminals.OpenUpload(ctx, "t1", "arquivo.bin", 12, nil)
if err != nil {
	return err
}
defer up.Close()
if _, err := up.WriteChunk(ctx, []byte("conteudo-12b")); err != nil {
	return err
}
res, err := up.Finish(ctx)
if err != nil {
	return err
}
fmt.Println(res.Path, res.Bytes)
```

### Upload.Offset

Retorna o total acumulado de bytes brutos já confirmados pelo herdr-core nesta transferência.

**Quando usar:** Acompanhe o progresso do envio ou verifique quantos bytes faltam antes de chamar Finish.

**Rota da API:** Leitura local do deslocamento confirmado em memória, sem chamada de rede.

```go
func (u *Upload) Offset() uint64
```

**Retorno:** `uint64`. Inteiro uint64 com os bytes confirmados até o momento.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
up, err := client.Terminals.OpenUpload(ctx, "t1", "arquivo.bin", 12, nil)
if err != nil {
	return err
}
defer up.Close()
fmt.Println(up.Offset())
```

### Upload.TransferID

Devolve o identificador hexadecimal da transferência aceito pelo herdr-core.

**Quando usar:** Registre ou correlacione o ID da transferência em logs de diagnóstico.

**Rota da API:** Leitura local do identificador da sessão de upload, sem chamada de rede.

```go
func (u *Upload) TransferID() string
```

**Retorno:** `string`. String hexadecimal entre 16 e 64 caracteres.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
up, err := client.Terminals.OpenUpload(ctx, "t1", "arquivo.bin", 12, nil)
if err != nil {
	return err
}
defer up.Close()
fmt.Println(up.TransferID())
```

### Upload.WriteChunk

Envia o próximo bloco de bytes do arquivo no deslocamento atual (terminal.put_chunk) sem expor os dados em logs e sem retry automático.

**Quando usar:** Chame em sequência para transmitir arquivos grandes em blocos de até MaxPutChunkBytes.

**Rota da API:** Chamada JSON-RPC "terminal.put_chunk" na conexão binária dedicada, sem rota HTTP REST.

```go
func (u *Upload) WriteChunk(ctx context.Context, data []byte) (PutPieceResult, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada. |
| `data` | `[]byte` | Sim | Bytes brutos do bloco atual (até MaxPutChunkBytes). |

**Retorno:** `(PutPieceResult, error)`. PutPieceResult com o novo total acumulado de bytes confirmados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Bytes` | `uint64` | Total acumulado de bytes brutos já confirmados pelo herdr-core nesta transferência. |

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
up, err := client.Terminals.OpenUpload(ctx, "t1", "arquivo.bin", 12, nil)
if err != nil {
	return err
}
defer up.Close()
res, err := up.WriteChunk(ctx, []byte("conteudo-12b"))
if err != nil {
	return err
}
fmt.Println(res.Bytes)
```

## Opções de configuração

### WithAutoHello

Define se o cliente executa automaticamente o handshake hello ao conectar pela primeira vez.

**Quando usar:** Use em NewClient para desabilitar o hello automático caso queira chamar Client.Hello manualmente com opções próprias.

```go
func WithAutoHello(enabled bool) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `enabled` | `bool` | Sim | Quando true, executa o handshake hello automaticamente ao conectar. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := herdrcore.WithAutoHello(false)
fmt.Println(opt != nil)
```

### WithAutoStart

Autoriza ou bloqueia iniciar automaticamente o daemon herdr-core se nenhum processo estiver escutando no socket.

**Quando usar:** Use em NewClient apenas quando sua aplicação tiver permissão explícita para subir um daemon local.

```go
func WithAutoStart(allow bool) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `allow` | `bool` | Sim | Quando true, permite iniciar o herdr-core se não estiver rodando. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := herdrcore.WithAutoStart(false)
fmt.Println(opt != nil)
```

### WithCommand

Configura um processo filho personalizado cujo stdin e stdout servem de transporte JSON-RPC para o cliente.

**Quando usar:** Use para conectar por um túnel próprio ou binário ponte customizado.

```go
func WithCommand(program string, args ...string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `program` | `string` | Sim | Caminho ou nome do executável a iniciar como transporte. |
| `args` | `...string` | Não | Argumentos passados ao executável de transporte. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := herdrcore.WithCommand("/usr/bin/env", "hc", "connect")
fmt.Println(opt != nil)
```

### WithDialFunc

Fornece uma função customizada que abre a conexão de transporte (net.Conn) do cliente.

**Quando usar:** Use em testes com net.Pipe em memória ou sobre transportes personalizados.

```go
func WithDialFunc(fn func(ctx context.Context) (net.Conn, error)) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `fn` | `func(ctx context.Context) (net.Conn, error)` | Sim | Função que retorna uma net.Conn conectada ao servidor herdr-core. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := herdrcore.WithDialFunc(func(ctx context.Context) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, "unix", "/tmp/herdr-teste.sock")
})
fmt.Println(opt != nil)
```

### WithEnv

Define o conjunto de variáveis de ambiente usado ao iniciar processos auxiliares de transporte.

**Quando usar:** Use para isolar o ambiente de subprocossos SSH ou hc connect.

```go
func WithEnv(env []string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `env` | `[]string` | Sim | Lista de variáveis no formato CHAVE=VALOR. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := herdrcore.WithEnv([]string{"LANG=C.UTF-8"})
fmt.Println(opt != nil)
```

### WithHCConnect

Configura o cliente para falar com o herdr-core usando o subcomando 'hc connect' pelo binário informado.

**Quando usar:** Use no Windows ou quando quiser delegar a descoberta do core ao binário hc.

```go
func WithHCConnect(hcPath string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `hcPath` | `string` | Sim | Caminho do executável hc (vazio busca 'hc' no PATH). |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := herdrcore.WithHCConnect("hc")
fmt.Println(opt != nil)
```

### WithLogger

Configura um *slog.Logger para registrar eventos de depuração de transporte e chamadas JSON-RPC sem vazar segredos.

**Quando usar:** Use para acompanhar reconexões, latência e erros de protocolo.

```go
func WithLogger(logger *slog.Logger) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `logger` | `*slog.Logger` | Não | Instância de *slog.Logger. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := herdrcore.WithLogger(slog.Default())
fmt.Println(opt != nil)
```

### WithMaxMessageBytes

Define o limite máximo de bytes por mensagem JSON-RPC aceita ou enviada pelo cliente.

**Quando usar:** Use para proteger a aplicação contra mensagens excessivamente grandes.

```go
func WithMaxMessageBytes(n int) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int` | Sim | Limite máximo positivo em bytes. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := herdrcore.WithMaxMessageBytes(8 << 20)
fmt.Println(opt != nil)
```

### WithSSH

Configura o cliente para conectar a um herdr-core remoto através de SSH seguro.

**Quando usar:** Use para controlar terminais, arquivos e comandos em outra máquina via SSH.

```go
func WithSSH(target string, opts ...SSHOption) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `target` | `string` | Sim | Destino SSH no formato usuario@host ou alias do ssh_config. |
| `opts` | `...SSHOption` | Não | Opções extras de SSH como porta, chave, known_hosts e sessão remota. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := herdrcore.WithSSH("deploy@example.com", herdrcore.WithSSHPort(2222))
fmt.Println(opt != nil)
```

### WithSession

Define o nome da sessão local do herdr-core usada para resolver o caminho do socket Unix.

**Quando usar:** Use quando precisar conectar a uma sessão nomeada diferente da padrão.

```go
func WithSession(session string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `session` | `string` | Sim | Nome da sessão local do herdr-core. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := herdrcore.WithSession("dev")
fmt.Println(opt != nil)
```

### WithSocketPath

Define explicitamente o caminho do socket Unix local ao qual o cliente se conectará.

**Quando usar:** Use em testes ou quando o daemon herdr-core escutar em um caminho customizado.

```go
func WithSocketPath(path string) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `path` | `string` | Sim | Caminho completo do socket Unix. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := herdrcore.WithSocketPath("/tmp/herdr-teste.sock")
fmt.Println(opt != nil)
```

### WithTimeout

Define o tempo limite padrão para chamadas JSON-RPC feitas pelo cliente.

**Quando usar:** Use para ajustar quanto tempo o cliente aguarda resposta antes de cancelar a chamada.

```go
func WithTimeout(d time.Duration) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração positiva do limite de tempo. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := herdrcore.WithTimeout(15 * time.Second)
fmt.Println(opt != nil)
```

### WithVerifySocketOwner

Habilita ou desabilita a verificação de que o socket Unix pertence ao mesmo usuário do processo atual.

**Quando usar:** Use em ambientes compartilhados para manter a proteção padrão (true) ou ajustar em cenários controlados.

```go
func WithVerifySocketOwner(verify bool) Option
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `verify` | `bool` | Sim | Quando true, exige que o dono do socket corresponda ao usuário atual. |

**Retorno:** `Option`. Option para configurar NewClient ou NewClientFromEnv.

**Exemplo:**

```go
opt := herdrcore.WithVerifySocketOwner(true)
fmt.Println(opt != nil)
```

## Funções auxiliares

### NewClient

Cria um cliente do herdr-core configurado com as opções informadas, sem abrir conexão imediata.

**Quando usar:** Use na inicialização da aplicação para configurar socket, SSH, hc connect, timeout e logger.

```go
func NewClient(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções funcionais opcionais para ajustar o comportamento da operação. |

**Retorno:** `(*Client, error)`. Ponteiro para Client pronto para conectar, ou ErrConfig se alguma opção for inválida.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
c, err := herdrcore.NewClient(
	herdrcore.WithSocketPath("/tmp/herdr-teste.sock"),
	herdrcore.WithTimeout(10 * time.Second),
)
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewClientFromEnv

Cria um cliente do herdr-core lendo variáveis de ambiente (como sessão e socket) combinadas com opções explícitas.

**Quando usar:** Use em ferramentas CLI ou serviços que herdam a configuração de sessão do ambiente.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `opts` | `...Option` | Não | Opções funcionais opcionais para ajustar o comportamento da operação. |

**Retorno:** `(*Client, error)`. Ponteiro para Client configurado, ou erro se alguma variável de ambiente for inválida.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
c, err := herdrcore.NewClientFromEnv(herdrcore.WithTimeout(10 * time.Second))
if err != nil {
	return err
}
fmt.Println(c != nil)
```

### NewSecret

Encapsula um texto sensível em Secret para mascará-lo automaticamente em logs, fmt e JSON.

**Quando usar:** Use sempre que manipular valores sensíveis enviados em ambiente ou parâmetros.

```go
func NewSecret(value string) Secret
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `value` | `string` | Sim | Valor sensível encapsulado em Secret ou dado serializável enviado ao core. |

**Retorno:** `Secret`. Valor Secret protegido contra impressão acidental.

**Exemplo:**

```go
sec := herdrcore.NewSecret("segredo-ficticio")
fmt.Println(sec)
```

### ResolveSocketPath

Calcula o caminho do socket Unix do herdr-core para uma sessão sem tentar conectar a ele.

**Quando usar:** Use para inspecionar ou exibir qual socket local será utilizado para uma sessão.

```go
func ResolveSocketPath(session string) (string, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `session` | `string` | Sim | Nome da sessão do herdr-core (vazio usa DefaultSession). |

**Retorno:** `(string, error)`. Caminho absoluto resolvido do socket Unix, ou ErrSocketPathTooLong se ultrapassar o limite do sistema.

**Erros para tratar:**

- `ErrCoreNotRunning`: Nenhum daemon herdr-core está escutando no socket configurado. Inicie o core ou habilite WithAutoStart(true) conscientemente.
- `ErrConnectionLost`: A conexão foi perdida durante a chamada. Em operações de escrita, verifique o estado antes de repetir.
- `ErrUnknownOutcome`: A escrita já havia sido enviada quando ocorreu falha de rede ou resposta inválida. Consulte o estado atual antes de tentar novamente.
- `ErrInvalidParams`: O herdr-core recusou os parâmetros enviados. Confira nomes, caminhos e limites.
- `ErrNotFound`: O recurso solicitado não existe no core. Confirme o identificador ou endereço do terminal.

**Exemplo:**

```go
sock, err := herdrcore.ResolveSocketPath("teste")
if err != nil {
	return err
}
fmt.Println(sock)
```

### WithAttachAutoCredit

Controla se a sessão de attach devolve créditos de fluxo automaticamente ao servidor conforme o consumidor lê frames.

**Quando usar:** Use em Terminals.Attach para desligar o crédito automático se sua aplicação controlar o backpressure manualmente.

```go
func WithAttachAutoCredit(enabled bool) AttachOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `enabled` | `bool` | Sim | Quando true, envia frames de crédito automaticamente. |

**Retorno:** `AttachOption`. AttachOption para passar em Terminals.Attach.

**Exemplo:**

```go
opt := herdrcore.WithAttachAutoCredit(true)
fmt.Println(opt != nil)
```

### WithAttachCreditThreshold

Define quantos bytes precisam ser lidos no attach antes de emitir um novo frame de crédito.

**Quando usar:** Use em Terminals.Attach para ajustar a frequência de mensagens de controle de fluxo.

```go
func WithAttachCreditThreshold(bytes uint32) AttachOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `bytes` | `uint32` | Sim | Quantidade de bytes consumidos que dispara devolução de crédito. |

**Retorno:** `AttachOption`. AttachOption para passar em Terminals.Attach.

**Exemplo:**

```go
opt := herdrcore.WithAttachCreditThreshold(65536)
fmt.Println(opt != nil)
```

### WithAttachDetachTimeout

Define quanto tempo o encerramento da sessão de attach aguarda confirmação limpa antes de fechar a conexão.

**Quando usar:** Use em Terminals.Attach para controlar o prazo máximo de desconexão.

```go
func WithAttachDetachTimeout(d time.Duration) AttachOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração positiva de espera durante o detach. |

**Retorno:** `AttachOption`. AttachOption para passar em Terminals.Attach.

**Exemplo:**

```go
opt := herdrcore.WithAttachDetachTimeout(3 * time.Second)
fmt.Println(opt != nil)
```

### WithAttachFrameBuffer

Define a capacidade do canal em memória que armazena frames recebidos na sessão de attach.

**Quando usar:** Use em Terminals.Attach para ajustar o buffer conforme a taxa de saída do terminal.

```go
func WithAttachFrameBuffer(size int) AttachOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `size` | `int` | Sim | Quantidade máxima de frames enfileirados em memória. |

**Retorno:** `AttachOption`. AttachOption para passar em Terminals.Attach.

**Exemplo:**

```go
opt := herdrcore.WithAttachFrameBuffer(128)
fmt.Println(opt != nil)
```

### WithAttachMaxFrameBytes

Limita o tamanho máximo em bytes aceito por frame binário durante o attach.

**Quando usar:** Use em Terminals.Attach para restringir o consumo de memória por frame.

```go
func WithAttachMaxFrameBytes(n int) AttachOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `n` | `int` | Sim | Tamanho máximo positivo em bytes por frame. |

**Retorno:** `AttachOption`. AttachOption para passar em Terminals.Attach.

**Exemplo:**

```go
opt := herdrcore.WithAttachMaxFrameBytes(1 << 20)
fmt.Println(opt != nil)
```

### WithEventBuffer

Define a capacidade do buffer de eventos em memória para Events.Subscribe.

**Quando usar:** Use em Events.Subscribe quando houver picos de eventos e você quiser absorver rajadas.

```go
func WithEventBuffer(size int) SubscribeOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `size` | `int` | Sim | Quantidade de eventos mantidos em fila antes de acionar a política de estouro. |

**Retorno:** `SubscribeOption`. SubscribeOption para passar em Events.Subscribe.

**Exemplo:**

```go
opt := herdrcore.WithEventBuffer(256)
fmt.Println(opt != nil)
```

### WithEventIdleTimeout

Define quanto tempo Events.Subscribe aguarda sem receber nenhum evento antes de encerrar ou reconectar.

**Quando usar:** Use em Events.Subscribe para detectar conexões silenciosamente mortas.

```go
func WithEventIdleTimeout(d time.Duration) SubscribeOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração máxima de inatividade permitida. |

**Retorno:** `SubscribeOption`. SubscribeOption para passar em Events.Subscribe.

**Exemplo:**

```go
opt := herdrcore.WithEventIdleTimeout(60 * time.Second)
fmt.Println(opt != nil)
```

### WithOnEventDropped

Registra um callback chamado sempre que um evento é descartado pela política de consumidor lento.

**Quando usar:** Use em Events.Subscribe para contabilizar métricas ou alertar quando o consumidor não acompanha o ritmo.

```go
func WithOnEventDropped(fn func(Event)) SubscribeOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `fn` | `func(Event)` | Sim | Função chamada com o Event descartado. |

**Retorno:** `SubscribeOption`. SubscribeOption para passar em Events.Subscribe.

**Exemplo:**

```go
opt := herdrcore.WithOnEventDropped(func(ev herdrcore.Event) {
	fmt.Println(ev.Method)
})
fmt.Println(opt != nil)
```

### WithReconnect

Habilita ou desabilita reconexão automática em Events.Subscribe quando a conexão cai.

**Quando usar:** Use em Events.Subscribe para manter assinaturas longas vivas mesmo após quedas transitórias.

```go
func WithReconnect(enabled bool) SubscribeOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `enabled` | `bool` | Sim | Quando true, reconecta automaticamente usando backoff exponencial. |

**Retorno:** `SubscribeOption`. SubscribeOption para passar em Events.Subscribe.

**Exemplo:**

```go
opt := herdrcore.WithReconnect(true)
fmt.Println(opt != nil)
```

### WithReconnectBackoff

Ajusta os intervalos inicial e máximo de espera entre tentativas de reconexão em Events.Subscribe.

**Quando usar:** Use junto com WithReconnect(true) para controlar a cadência de reconexão.

```go
func WithReconnectBackoff(initial, maxDelay time.Duration) SubscribeOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `initial` | `time.Duration` | Sim | Tempo de espera antes da primeira reconexão. |
| `maxDelay` | `time.Duration` | Sim | Limite superior de espera entre tentativas consecutivas. |

**Retorno:** `SubscribeOption`. SubscribeOption para passar em Events.Subscribe.

**Exemplo:**

```go
opt := herdrcore.WithReconnectBackoff(500*time.Millisecond, 10*time.Second)
fmt.Println(opt != nil)
```

### WithSSHBinary

Substitui o caminho do executável ssh usado pelo transporte WithSSH.

**Quando usar:** Use quando o cliente OpenSSH estiver em um caminho fora do PATH padrão.

```go
func WithSSHBinary(path string) SSHOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `path` | `string` | Sim | Caminho absoluto do binário ssh. |

**Retorno:** `SSHOption`. SSHOption para passar em WithSSH.

**Exemplo:**

```go
opt := herdrcore.WithSSHBinary("/usr/bin/ssh")
fmt.Println(opt != nil)
```

### WithSSHConnectTimeout

Define o tempo limite para estabelecer a conexão SSH inicial.

**Quando usar:** Use em WithSSH para evitar bloqueio longo quando o servidor remoto estiver inacessível.

```go
func WithSSHConnectTimeout(d time.Duration) SSHOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `d` | `time.Duration` | Sim | Duração positiva de timeout de conexão SSH. |

**Retorno:** `SSHOption`. SSHOption para passar em WithSSH.

**Exemplo:**

```go
opt := herdrcore.WithSSHConnectTimeout(10 * time.Second)
fmt.Println(opt != nil)
```

### WithSSHIdentityFile

Especifica o caminho do arquivo de chave privada SSH usado na autenticação.

**Quando usar:** Use em WithSSH quando precisar escolher uma chave específica em vez da padrão do agente SSH.

```go
func WithSSHIdentityFile(path string) SSHOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `path` | `string` | Sim | Caminho do arquivo de chave privada SSH. |

**Retorno:** `SSHOption`. SSHOption para passar em WithSSH.

**Exemplo:**

```go
opt := herdrcore.WithSSHIdentityFile("/tmp/chave-ficticia")
fmt.Println(opt != nil)
```

### WithSSHKnownHostsFile

Especifica o arquivo known_hosts usado para verificar a identidade do servidor SSH.

**Quando usar:** Use em WithSSH para fixar a lista de hosts confiáveis em ambientes isolados.

```go
func WithSSHKnownHostsFile(path string) SSHOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `path` | `string` | Sim | Caminho do arquivo known_hosts. |

**Retorno:** `SSHOption`. SSHOption para passar em WithSSH.

**Exemplo:**

```go
opt := herdrcore.WithSSHKnownHostsFile("/tmp/known_hosts")
fmt.Println(opt != nil)
```

### WithSSHPort

Define a porta TCP usada na conexão SSH remota.

**Quando usar:** Use em WithSSH quando o servidor SSH escutar em uma porta diferente da 22.

```go
func WithSSHPort(port int) SSHOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `port` | `int` | Sim | Número da porta TCP entre 1 e 65535. |

**Retorno:** `SSHOption`. SSHOption para passar em WithSSH.

**Exemplo:**

```go
opt := herdrcore.WithSSHPort(2222)
fmt.Println(opt != nil)
```

### WithSSHRemoteHC

Define o nome ou caminho do binário hc executado na máquina remota via SSH.

**Quando usar:** Use em WithSSH se o binário hc remoto não estiver no PATH padrão do shell não interativo.

```go
func WithSSHRemoteHC(name string) SSHOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `name` | `string` | Sim | Caminho ou nome do executável hc na máquina remota. |

**Retorno:** `SSHOption`. SSHOption para passar em WithSSH.

**Exemplo:**

```go
opt := herdrcore.WithSSHRemoteHC("/usr/local/bin/hc")
fmt.Println(opt != nil)
```

### WithSSHSession

Escolhe o nome da sessão do herdr-core na máquina remota conectada por SSH.

**Quando usar:** Use em WithSSH quando o servidor remoto rodar uma sessão nomeada específica.

```go
func WithSSHSession(session string) SSHOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `session` | `string` | Sim | Nome da sessão remota do herdr-core. |

**Retorno:** `SSHOption`. SSHOption para passar em WithSSH.

**Exemplo:**

```go
opt := herdrcore.WithSSHSession("prod")
fmt.Println(opt != nil)
```

### WithSlowConsumerPolicy

Escolhe como Events.Subscribe reage quando o buffer de eventos enche (bloquear, descartar mais novo ou descartar mais antigo).

**Quando usar:** Use em Events.Subscribe para evitar travar a conexão ou para priorizar eventos recentes.

```go
func WithSlowConsumerPolicy(policy OverflowPolicy) SubscribeOption
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `policy` | `OverflowPolicy` | Sim | Política de estouro (OverflowBlock, OverflowDropNewest ou OverflowDropOldest). |

**Retorno:** `SubscribeOption`. SubscribeOption para passar em Events.Subscribe.

**Exemplo:**

```go
opt := herdrcore.WithSlowConsumerPolicy(herdrcore.OverflowDropOldest)
fmt.Println(opt != nil)
```

## Constantes e enums

| Constante | Valor | Descrição |
| --- | --- | --- |
| `DefaultAttachCreditThreshold` | `-` | Quantidade padrão de bytes consumidos antes de devolver créditos de controle de fluxo ao servidor durante o attach. |
| `DefaultAttachFrameBuffer` | `128` | Tamanho padrão do canal em memória para frames recebidos em uma sessão de attach. |
| `DefaultEventBuffer` | `64` | Tamanho padrão do buffer interno para eventos recebidos em Events.Subscribe. |
| `DefaultEventIdleTimeout` | `-` | Tempo máximo padrão sem receber eventos antes de encerrar ou reconectar uma assinatura. |
| `DefaultMaxMessageBytes` | `-` | Limite padrão de tamanho em bytes aceito por mensagem JSON-RPC trocada com o core. |
| `DefaultPutChunkBytes` | `-` | Tamanho padrão de cada bloco enviado em transferências por partes (PutReader). |
| `DefaultReconnectInitialBackoff` | `-` | Intervalo inicial de espera antes da primeira tentativa de reconexão em Events.Subscribe. |
| `DefaultReconnectMaxBackoff` | `-` | Intervalo máximo de espera entre tentativas de reconexão em Events.Subscribe. |
| `DefaultSession` | `"default"` | Nome da sessão padrão do herdr-core usada quando nenhuma sessão explícita é informada. |
| `DefaultTimeout` | `-` | Tempo limite padrão aplicado às chamadas JSON-RPC feitas pelo cliente. |
| `FrameAutomaticInput` | `6` | Tipo de frame binário do protocolo attach que transporta respostas automáticas do emulador de terminal. |
| `FrameClose` | `2` | Tipo de frame binário que sinaliza o encerramento ordenado da sessão de attach. |
| `FrameCredit` | `1` | Tipo de frame binário usado para devolver créditos de fluxo ao servidor no attach. |
| `FrameData` | `0` | Tipo de frame binário que carrega bytes de entrada ou saída do terminal no attach. |
| `FrameFacts` | `5` | Tipo de frame binário com metadados e capacidades do terminal conectado no attach. |
| `FrameFocus` | `4` | Tipo de frame binário que informa ganho ou perda de foco na janela do terminal. |
| `FrameResize` | `3` | Tipo de frame binário que comunica redimensionamento de colunas e linhas no attach. |
| `FrameSizeControl` | `7` | Tipo de frame binário usado para negociar quem controla o tamanho do terminal no attach. |
| `MaxAttachFrameBytes` | `-` | Tamanho máximo permitido em bytes para um único frame binário no attach. |
| `MaxDocumentBytes` | `-` | Limite máximo em bytes para o valor serializado em Documents.Set. |
| `MaxExecInputBytes` | `-` | Limite máximo em bytes para a entrada padrão enviada em Machines.Exec. |
| `MaxExecTimeout` | `-` | Duração máxima aceita para o tempo limite de execução em Machines.Exec. |
| `MaxFileBytes` | `-` | Tamanho máximo em bytes aceito em operações diretas de Files.Write. |
| `MaxPutBytes` | `-` | Tamanho máximo em bytes aceito em envio único por Terminals.Put. |
| `MaxPutChunkBytes` | `-` | Tamanho máximo em bytes permitido por bloco em transferências fragmentadas. |
| `ProtocolGeneration` | `1` | Número da geração do protocolo JSON-RPC exigida por esta versão do SDK (geração 1). |

### ChildrenMode

Regra de espera aplicada aos terminais filhos em Terminals.Wait.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ChildrenAll` | `all` | Aguarda até que todos os terminais filhos atendam à condição. |
| `ChildrenAny` | `any` | Retorna assim que qualquer terminal filho atender à condição. |

### IdleOrWorking

Condição de estado esperada antes de enviar texto em SendOptions.If.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `IfIdle` | `idle` | Envia apenas quando o terminal estiver ocioso aguardando entrada. |
| `IfWorking` | `working` | Envia apenas quando o terminal estiver trabalhando ativamente. |

### InterruptOutcome

Desfecho observado após enviar uma interrupção ao terminal.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `InterruptExited` | `exited` | O processo do terminal encerrou completamente. |
| `InterruptStillWorking` | `still_working` | O terminal continuou trabalhando mesmo após a interrupção. |
| `InterruptStopped` | `stopped` | A tarefa atual foi interrompida e o terminal voltou a ficar disponível. |
| `InterruptUnknown` | `unknown` | Não foi possível determinar o desfecho dentro do prazo. |

### MachineState

Estado atual de conectividade de uma máquina remota no herdr-core.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `MachineConnected` | `connected` | Conectada e pronta para receber comandos. |
| `MachineConnecting` | `connecting` | Estabelecendo conexão no momento. |
| `MachineNeedsLogin` | `needs_login` | Aguardando autenticação manual ou login interativo. |
| `MachineUnreachable` | `unreachable` | Inacessível pela rede ou com falha de transporte. |

### OverflowPolicy

Política aplicada quando o buffer de eventos de Events.Subscribe fica cheio.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `OverflowBlock` | `OverflowBlock` | Aguarda espaço no buffer sem descartar eventos. |
| `OverflowDropNewest` | `OverflowDropNewest` | Descarta o novo evento que chegou com o buffer cheio. |
| `OverflowDropOldest` | `OverflowDropOldest` | Descarta o evento mais antigo da fila para abrir espaço ao mais recente. |

### ReadHow

Origem do texto devolvido por Terminals.Read.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ReadHowHistory` | `history` | Texto obtido exclusivamente do histórico de rolagem. |
| `ReadHowScreen` | `screen` | Texto capturado da grade atual da tela. |
| `ReadHowStitched` | `stitched` | Combinação do histórico recente com a tela atual. |

### ScreenQuality

Precisão da captura da tela do terminal.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ScreenExact` | `exact` | Captura exata da grade do emulador. |
| `ScreenInexact` | `inexact` | Captura aproximada ou reconstruída. |

### StatusKind

Motivo pelo qual um terminal ou agente aguarda interação humana.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `StatusKindAuth` | `auth` | Aguardando autenticação ou login. |
| `StatusKindPermission` | `permission` | Aguardando aprovação de permissão para executar uma ação. |
| `StatusKindQuestion` | `question` | Aguardando resposta a uma pergunta feita ao usuário. |

### StatusState

Ciclo de trabalho reportado por um terminal ou agente.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `StatusBlocked` | `blocked` | Parado aguardando entrada ou aprovação externa. |
| `StatusDone` | `done` | Tarefa concluída com sucesso. |
| `StatusError` | `error` | Tarefa interrompida por erro. |
| `StatusIdle` | `idle` | Ocioso e pronto para receber nova instrução. |
| `StatusWorking` | `working` | Executando trabalho ativamente. |

### TerminalReason

Motivo pelo qual um terminal deixou de estar ativo.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `ReasonExited` | `exited` | O processo terminou normalmente retornando um código de saída. |
| `ReasonHolderLost` | `holder_lost` | O processo holder responsável pelo terminal foi perdido. |
| `ReasonHostShutdown` | `host_shutdown` | A máquina hospedeira foi desligada ou reiniciada. |
| `ReasonKilled` | `killed` | O terminal foi encerrado explicitamente por Terminals.Kill. |
| `ReasonServerStop` | `server_stop` | O daemon herdr-core foi parado. |
| `ReasonSignaled` | `signaled` | O processo foi encerrado por um sinal do sistema operacional. |
| `ReasonSpawnPending` | `spawn_pending` | O processo ainda aguardava inicialização. |
| `ReasonStoppedByRestart` | `stopped_by_restart` | O terminal foi encerrado devido a um reinício do servidor. |

### TerminalState

Ciclo de vida principal de um terminal no herdr-core.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `TerminalStateFinished` | `finished` | Terminal encerrado, disponível apenas para leitura de histórico. |
| `TerminalStateLive` | `live` | Terminal ativo e em execução. |

### WaitReason

Motivo pelo qual Terminals.Wait retornou ao chamador.

| Constante | Valor | Descrição |
| --- | --- | --- |
| `WaitReasonChildren` | `children` | A condição definida para os terminais filhos foi atingida. |
| `WaitReasonExit` | `exit` | O terminal monitorado encerrou. |
| `WaitReasonMessage` | `message` | Uma nova mensagem ou turno chegou. |
| `WaitReasonNotStarted` | `not_started` | O terminal monitorado ainda não iniciou trabalho. |
| `WaitReasonOutput` | `output` | Nova saída foi produzida no terminal. |
| `WaitReasonRunning` | `running` | O terminal passou para o estado em execução. |
| `WaitReasonStatus` | `status` | O status estruturado do terminal mudou. |
| `WaitReasonTimeout` | `timeout` | O tempo limite configurado expirou antes de outro evento. |

## Erros exportados

| Erro | Descrição |
| --- | --- |
| `ErrAlreadyAdded` | A máquina informada já está cadastrada no core. Consulte Machines.List para ver o registro existente. |
| `ErrBlocked` | O terminal está bloqueado aguardando aprovação ou resposta. Leia o status do terminal antes de enviar nova entrada. |
| `ErrCancelled` | A operação foi cancelada pelo chamador ou pelo servidor antes de concluir. |
| `ErrClosed` | O Client já foi encerrado com Close(). Crie um novo cliente antes de fazer novas chamadas. |
| `ErrConfig` | Configuração inválida passada ao construir o cliente ou o transporte. Revise as opções fornecidas. |
| `ErrConflict` | Conflito de versão ou estado no core (como Documents.Set com versão desatualizada). Leia o estado atual e tente de novo. |
| `ErrConnectionLost` | A conexão com o herdr-core caiu no meio da operação. Em escritas, confira o estado antes de repetir. |
| `ErrCoreNotRunning` | Nenhum herdr-core está escutando no socket configurado (o SDK não inicia o core sem WithAutoStart(true)). |
| `ErrEditFailed` | A edição de arquivo em Files.Edit não encontrou o trecho esperado. Releia o arquivo com Files.Read antes de ajustar. |
| `ErrFinished` | O terminal já terminou e não aceita mais entrada ou interação. |
| `ErrHCMissing` | O binário hc não foi encontrado no caminho esperado localmente ou na máquina remota. |
| `ErrIO` | Falha de entrada ou saída no sistema de arquivos ou terminal do host alvo. |
| `ErrIncompatible` | Versão ou recurso incompatível entre o SDK e o servidor herdr-core conectado. |
| `ErrInternal` | Erro interno inesperado reportado pelo servidor herdr-core. |
| `ErrInvalidParams` | Parâmetros recusados pelo herdr-core. Confira formatos, caminhos e campos obrigatórios. |
| `ErrInvalidResponse` | O servidor retornou uma resposta ilegível, nula ou sem o campo identificador obrigatório. |
| `ErrInvalidTemplate` | O template solicitado não existe ou possui definição inválida no core. |
| `ErrIteratorReused` | O iterador de Events.Subscribe foi reutilizado após terminar. Abra uma nova assinatura. |
| `ErrLive` | A operação exige um terminal encerrado, mas o terminal informado ainda está em execução. |
| `ErrMachineUnknown` | A máquina remota informada não foi encontrada no registro do core. Consulte Machines.List. |
| `ErrMessageTooLarge` | A mensagem excedeu o limite configurado em WithMaxMessageBytes. |
| `ErrMethodNotSupported` | O servidor herdr-core conectado não expõe o método JSON-RPC solicitado. |
| `ErrNameTaken` | Já existe um terminal ou máquina usando o nome informado. Escolha outro nome. |
| `ErrNeedsFramed` | A operação exige conexão enquadrada (framed) habilitada no handshake hello. |
| `ErrNeedsTarget` | A operação exige informar uma máquina ou alvo explícito. |
| `ErrNeedsUpdate` | O servidor herdr-core está desatualizado para o recurso solicitado e precisa ser atualizado. |
| `ErrNotFound` | O terminal, documento, arquivo ou recurso informado não foi encontrado no core. |
| `ErrNotText` | O arquivo alvo não é texto válido para edição ou leitura textual. |
| `ErrSocketPathTooLong` | O caminho do socket Unix ultrapassa o limite máximo permitido pelo sistema operacional. |
| `ErrSocketPermission` | Permissão negada ao acessar o socket Unix ou o diretório pai do herdr-core. |
| `ErrSpawnFailed` | O herdr-core não conseguiu iniciar o processo ou terminal solicitado. Verifique o comando e o diretório de trabalho. |
| `ErrStatusMismatch` | O status atual do terminal não corresponde à condição exigida em SendOptions.If. |
| `ErrUnavailable` | Serviço ou recurso temporariamente indisponível no herdr-core. |
| `ErrUnknownOutcome` | A escrita foi enviada mas a confirmação falhou ou perdeu conexão. Consulte o estado real (Terminals.Get, Files.Read, Documents.Get ou Machines.List) antes de repetir. |
| `ErrUnreachable` | A máquina remota configurada não está acessível pela rede ou SSH. |
| `ErrUnsupportedGeneration` | A geração do protocolo retornada pelo servidor não é compatível com ProtocolGeneration. |
| `ErrUnsupportedPlatform` | Socket Unix direto não é suportado nesta plataforma (como Windows); use WithHCConnect ou WithSSH. |

