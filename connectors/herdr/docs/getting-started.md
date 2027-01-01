# Primeiros passos

Este guia mostra como instalar o `herdrcore`, conectar a um `herdr-core` em
execução (local ou remoto por SSH) e executar as primeiras operações.

## Requisitos

- Go 1.26.0 ou mais novo.
- `herdr-core` (`hc`) em execução na máquina local ou acessível via SSH (protocolo geração 1, conferido na versão `0.1.23`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/herdr@latest
```

## Conectar ao core local

Por padrão, o `Client` conecta via socket Unix na sessão `default` sem iniciar
um core parado:

```go
client, err := herdrcore.NewClientFromEnv()
if err != nil {
	return err
}
defer client.Close()

status, err := client.Server.Status(ctx)
if err != nil {
	return err
}
fmt.Println(status.Version, status.Uptime())
```

Se nenhum core estiver rodando no socket resolvido, a chamada devolve
`ErrCoreNotRunning`. Inicie o core explicitamente com `hc server start` ou, se
quiser usar `hc connect` permitindo inicialização automática, passe
`WithHCConnect("")` combinado com `WithAutoStart(true)`.

## Conectar a um core remoto por SSH

Para controlar um `herdr-core` em outro servidor (como uma VPS na StayCloud),
use `WithSSH`:

```go
client, err := herdrcore.NewClient(
	herdrcore.WithSSH("deploy@vps.staycloud.example",
		herdrcore.WithSSHPort(2222),
		herdrcore.WithSSHSession("default"),
	),
)
```

Você também pode usar `WithCommand("ssh", "box", "hc", "connect")` para passar
um comando personalizado com argumentos separados (sem shell).

## Comportamento no Windows

No Windows, o `herdr-core` escuta em named pipes (`\\.\pipe\...`), e não em
sockets Unix. Como o SDK usa apenas a biblioteca padrão do Go:

- `ResolveSocketPath` e o modo padrão por socket devolvem `ErrUnsupportedPlatform` no Windows.
- Para conectar localmente no Windows com `WithHCConnect("hc")`, passe também `WithAutoStart(true)`: sem sonda de socket Unix local, o SDK recusa rodar `hc connect` sem autorização explícita para iniciar um core parado.
- Para conectar a um servidor Linux/macOS a partir do Windows, use `WithSSH` (note que o `hc connect` remoto inicia o core lá se estiver parado).

## Próximos passos

- Leia [Terminais e operações](terminals.md) para criar, listar, ler, enviar texto e aguardar terminais.
- Leia [Erros e resultado desconhecido](errors.md) para tratar quedas e erros de protocolo.
- Leia [Testes com herdrcoretest](testing.md) para escrever testes sem tocar no socket real.
