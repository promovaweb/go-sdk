# Terminais e operações

O `Client` agrupa os 36 métodos do contrato OpenRPC em `Client`,
`Client.Server`, `Client.Templates`, `Client.Terminals`, `Client.Events`,
`Client.Files`, `Client.Documents` e `Client.Machines`. Esta página cobre
`hello`, `rpc.discover`, `server.*`, `templates.list` e as operações de
controle de `terminal.*` (para eventos, tela ao vivo, arquivos, documentos e
máquinas, veja os guias dedicados em [docs/README.md](README.md)). Todos os
tipos de entrada são separados dos tipos de resposta, campos opcionais
distinguem ausência (`nil`) de zero explícito e enums de resposta usam tipos
`string` abertos para aceitar valores futuros do `herdr-core`.

## Handshake e descoberta

- `Client.Hello(ctx, opts)`: envia `hello` com a geração do protocolo (`1` por padrão) e valida compatibilidade. Com `WithAutoHello(true)` (padrão), o SDK executa esse handshake automaticamente ao abrir a conexão.
- `Client.Discover(ctx)`: chama `rpc.discover` e devolve o documento OpenRPC em `json.RawMessage`.

## Servidor (`Client.Server`)

- `Server.Status(ctx)`: retorna identidade do core, versão, PID, `Uptime()` (`time.Duration`), holders e contagem de terminais ativos e finalizados.
- `Server.Stop(ctx)`: encerra o core e seus programas (terminais com `keep` ficam pendentes para o próximo início).
- `Server.Restart(ctx, opts)`: reinício planejado mantendo programas vivos. `RestartOptions.Environment` aceita substituição de ambiente (exige `PATH`) e nunca é gravado em logs.

## Templates (`Client.Templates`)

- `Templates.List(ctx)`: lista os templates configurados em `~/.config/herdr-core/templates/`, incluindo eventual campo `Error` se o arquivo estiver inválido.

## Terminais (`Client.Terminals`)

### Criar (`Run`)

`Terminals.Run(ctx, &RunOptions{...})` cria um terminal novo:

- `Argv` ou `Line`: programa com argumentos separados ou linha de shell; quando ambos estão vazios, abre o shell padrão da máquina.
- `Env`: sobrescreve variáveis de ambiente no terminal. Nunca aparece em logs nem em erros.
- `NoNotify`: quando `true`, impede o core de digitar avisos automáticos no terminal pai.
- `OutliveParent`: quando `true`, mantém o terminal vivo quando o programa do pai termina. Por padrão, filhos encerram junto com o pai.
- `DieWithParent`: aceito por compatibilidade de schema, mas ignorado pelo `herdr-core` 0.1.23+ (use `OutliveParent` para alterar o comportamento padrão).
- `Keep`: recupera o terminal no lugar após perda inesperada.
- `Wait` e `Timeout` (`*time.Duration`): aguarda o término do trabalho e devolve `Output` e `WaitResult`.

### Listar, consultar, rotular e manter (`List`, `Get`, `Label`, `Keep`)

- `Terminals.List(ctx, &ListOptions{All, Labels})`: lista terminais ativos (ou todos com `All: new(true)`), filtráveis por `Labels`.
- `Terminals.Get(ctx, terminal, opts)`: consulta um terminal por endereço (`t7`), nome ou `machine/t7`.
- `Terminals.Label(ctx, terminal, labels)`: define pares `chave: valor`; valor vazio `""` remove o rótulo.
- `Terminals.Keep(ctx, terminal, keep)`: ativa ou desativa recuperação em queda para um terminal ativo.

### Ler, enviar texto, teclas, interromper e aguardar (`Read`, `Send`, `Keys`, `Interrupt`, `Wait`)

- `Terminals.Read(ctx, terminal, &ReadOptions{Lines})`: lê tela e histórico. `Lines: nil` omite o campo; `Lines: new(uint64(0))` pede explicitamente apenas a tela visível.
- `Terminals.Send(ctx, terminal, text, opts)`: cola `text` e pressiona Enter. O texto nunca aparece em logs nem em erros.
  - `Force`: quando `true`, entrega o texto mesmo se o programa estiver `blocked` (por exemplo para responder a um diálogo). Sem `Force`, devolve `ErrBlocked`.
  - `If`: aceita `IfIdle` (`"idle"`) ou `IfWorking` (`"working"`); devolve `ErrStatusMismatch` se o estado atual for diferente.
  - `Wait` e `Timeout` (`*time.Duration`): aguarda o turno iniciado por este envio.
- `Terminals.Wait(ctx, &WaitOptions{Terminal, Children, Output, Timeout})`: aguarda o fim de trabalho, saída de texto (`Output`) ou filhos (`ChildrenAny` / `ChildrenAll`). Sem prazo no `ctx`, o SDK não aplica o `DefaultTimeout` de 30 s: usa `Timeout` com folga quando informado, ou deixa o prazo configurado no core (padrão 180 s) decidir. O mesmo vale para `Run` e `Send` com `Wait: true` e para `Interrupt` (padrão 10 s no core). Um prazo explícito no `ctx` de quem chama continua valendo sempre.
- `Terminals.Keys(ctx, terminal, keys, opts)`: envia teclas nomeadas (`"enter"`, `"esc"`, `"ctrl+c"`, etc.).
- `Terminals.Interrupt(ctx, terminal, opts)`: envia a tecla de interrupção (`esc` para programas que reportam status, `ctrl+c` nos demais) e devolve o resultado observado.

### Encerrar e remover (`Kill`, `Remove`)

- `Terminals.Kill(ctx, terminal, opts)`: encerra o programa no terminal.
- `Terminals.Remove(ctx, terminal, opts)`: remove o registro de um terminal finalizado (devolve `ErrLive` se ainda estiver ativo).
