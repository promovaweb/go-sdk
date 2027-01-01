# Segurança

## Limite de confiança do herdr-core

O `herdr-core` executa comandos e agentes com o acesso integral da conta do
sistema operacional que o executa. Ele não aplica isolamento de sandbox nem
controle de permissão por cliente.

- Mantenha sockets Unix em diretórios `0700` pertencentes ao próprio usuário.
- Por padrão, `WithVerifySocketOwner(true)` confere dono e permissões do socket e do diretório pai antes de conectar (e valida `SO_PEERCRED` no Linux).
- Conectar nunca inicia um core local parado por padrão. Para autorizar `hc connect` local a iniciar o core (inclusive no Windows, onde não há sonda de socket Unix), passe `WithAutoStart(true)` de forma explícita. Em conexões remotas com `WithSSH` ou `WithCommand` chamando `hc connect`, o `hc` remoto pode iniciar o core lá porque não há sonda prévia.

## Conexões remotas por SSH

`WithSSH` executa o binário `ssh` diretamente com argumentos separados, sem
shell local, mantendo sempre:

- `BatchMode=yes`
- `StrictHostKeyChecking=yes`
- `ForwardAgent=no`
- `ClearAllForwardings=yes`
- `ConnectTimeout` configurado (padrão 10 s)

Destinos começando com `-`, caracteres de controle, espaços e `%` em caminhos
de chave ou `known_hosts` são recusados antes de iniciar o processo.

## Operações diretas na máquina alvo

`Machines.Exec`, `Files.Write` e `Files.Edit` agem diretamente no sistema
operacional da máquina alvo (local ou remota via `On`), sem sandbox adicional.
Valide sempre caminhos e argumentos antes de chamar essas operações e use
`argv` separado em `Machines.Exec` (o SDK não expõe linha de shell em
`machine.exec`).

## Proteção de dados sensíveis em logs e erros

- `RunOptions.Env`, `RestartOptions.Environment` e `ExecOptions.Env` nunca aparecem em logs `slog`, em `String()`, em `GoString()` (`%#v`) nem em erros retornados pelo SDK.
- O texto passado em `Terminals.Send`, o conteúdo de arquivos (`FileReadResult`, `FileEdit`), documentos (`DocGetResult`) e entrada/saída de comandos (`ExecOptions.Input`, `ExecResult.Stdout`, `ExecResult.Stderr`) nunca são gravados em logs nem devolvidos em mensagens de erro.
- Subprocessos iniciados por `WithHCConnect`, `WithCommand` ou `WithSSH` não herdam `os.Environ()` inteiro sem `WithEnv(...)`.
