# Configuração e conexão

## Variáveis de ambiente

`NewClientFromEnv(opts...)` lê as variáveis abaixo e aplica depois as opções
explícitas passadas na chamada (que têm prioridade):

| Variável | Padrão | Option equivalente | Função |
| --- | --- | --- | --- |
| `HC_SOCKET` | descoberta por sessão | `WithSocketPath` | sobrescreve o caminho do socket Unix |
| `HC_SESSION` | `default` | `WithSession` | seleciona a sessão do herdr-core |
| `XDG_RUNTIME_DIR` | `/run/user/<uid>` ou estado | `WithSocketPath` | diretório de runtime para o socket Unix |
| `XDG_STATE_HOME` | `~/.local/state` | `WithSocketPath` | diretório de estado usado como fallback |
| `HERDRCORE_TIMEOUT` | `30s` | `WithTimeout` | prazo padrão de cada chamada RPC |
| `HERDRCORE_HC_PATH` | `hc` | `WithHCConnect` | caminho explícito do executável `hc` |

## Ordem de descoberta do socket Unix

Quando `WithSocketPath` e `HC_SOCKET` não são definidos, `ResolveSocketPath`
segue exatamente a ordem documentada pelo `herdr-core`:

1. `$XDG_RUNTIME_DIR/herdr-core/<session>.sock` (quando `XDG_RUNTIME_DIR` é caminho absoluto).
2. No Linux, `/run/user/<uid>/herdr-core/<session>.sock` (quando `/run/user/<uid>` existe).
3. Fallback para o diretório de estado: `$XDG_STATE_HOME/herdr-core/<session>/<session>.sock` (ou `~/.local/state/herdr-core/<session>/<session>.sock`).

No Windows, `ResolveSocketPath` retorna `ErrUnsupportedPlatform`; use
`WithHCConnect` ou `WithSSH`.

## Opções principais

- `WithSocketPath(path)`: conecta direto ao socket Unix informado.
- `WithSession(session)`: seleciona o nome da sessão (`default` por padrão).
- `WithHCConnect(hcPath)`: conecta via `hc connect` por stdin/stdout. No Unix, sonda o socket antes para evitar iniciar um core parado sem `WithAutoStart(true)`; no Windows (sem sonda de socket Unix), recusa conectar sem `WithAutoStart(true)`.
- `WithCommand(program, args...)`: conecta via qualquer comando falando JSON-RPC por stdin/stdout, com argumentos separados. Se o comando chamar `hc connect`, o `hc` pode iniciar um core parado porque o SDK não faz sonda prévia de comandos genéricos.
- `WithSSH(target, sshOpts...)`: conecta a um core remoto via `ssh <opções> -- <target> hc connect`. Como não há sonda prévia do socket remoto, o `hc connect` inicia o core no servidor remoto caso esteja parado.
- `WithAutoStart(true)`: permite que `WithHCConnect` local inicie um core parado (obrigatório para `WithHCConnect` no Windows).
- `WithTimeout(d)`: prazo padrão por chamada quando o `context.Context` não tem prazo mais curto. Operações de espera e execução longa (`Terminals.Wait`, `Terminals.Interrupt`, `Run`/`Send` com `Wait: true` e `Machines.Exec`) não são cortadas por esse padrão: sem prazo no contexto, respeitam o prazo da operação com folga ou deixam o prazo configurado no core decidir; o prazo do `context.Context` de quem chama continua prevalecendo.
- `WithMaxMessageBytes(n)`: limite de bytes por mensagem JSON-RPC (padrão 16 MiB, suficiente para cargas de 8 MiB brutos codificadas em base64).
- `WithAutoHello(bool)`: controla o handshake `hello` automático ao conectar (padrão `true`).
- `WithLogger(logger)`: habilita logs de depuração em `slog` (sem `env` nem texto enviado).
